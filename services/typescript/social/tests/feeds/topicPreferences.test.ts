import { afterEach, describe, expect, it, vi } from "vitest";

import { createRecordFeedFeedbackHandler } from "../../src/modules/feeds/commands/recordFeedFeedback/recordFeedFeedback.handler.js";
import { createRecordTopicFeedbackHandler } from "../../src/modules/feeds/commands/recordTopicFeedback/recordTopicFeedback.handler.js";
import { applyTopicPreferences, loadTopicPreferences, primaryTopicOf, selectTopicCheckIn, toTopicPreferenceSets, topicCheckInCooldownMs } from "../../src/modules/feeds/services/topicPreferences.service.js";
import { topicPreferenceRepository } from "../../src/modules/feeds/repositories/topicPreference.repository.js";
import { topicFeedbackBodySchema } from "../../src/modules/feeds/validators/feeds.validator.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";
import { buildPostRow } from "../posts/socialPostFakes.fake.js";

const postId = "0192f0a0-0000-7000-8000-000000000001";
const cookingPost = buildPostRow({ id: postId, topics: ["Cooking"], text: "Jollof night #partyrice" });

vi.mock("../../src/modules/posts/services/postAccess.service.js", () => ({
  loadPostVisibleToViewer: async () => cookingPost,
}));

function fakeContext() {
  const saved: { userId: string; topic: string; sentiment: string }[] = [];
  const feedback: { postId: string; kind: string }[] = [];
  const client = {
    topicPreference: { upsert: async ({ create }: { create: { userId: string; topic: string; sentiment: string } }) => { saved.push(create); return create; } },
    feedFeedback: { create: async ({ data }: { data: { postId: string; kind: string } }) => { feedback.push(data); return data; } },
    post: { findFirst: async () => cookingPost },
  };
  return { context: { database: { client } } as unknown as HandlerContext, saved, feedback };
}

describe("topic preferences", () => {
  afterEach(() => vi.restoreAllMocks());

  const ranked = ["a", "b", "c", "d", "e", "f", "g", "h"].map((id) => ({ postId: id }));
  const topics = new Map<string, readonly string[]>([["b", ["football"]], ["h", ["cooking"]]]);

  it("excludes not-interested topics and lifts interested topics", () => {
    const ordered = applyTopicPreferences(ranked, topics, { interested: new Set(["cooking"]), notInterested: new Set(["football"]) });
    expect(ordered.map((candidate) => candidate.postId)).toEqual(["a", "h", "c", "d", "e", "f", "g"]);
    expect(applyTopicPreferences(ranked, topics, { interested: new Set(), notInterested: new Set() })).toEqual(ranked);
  });

  it("excludes unwanted topics even when they also match an interested topic", () => {
    const ordered = applyTopicPreferences(ranked, new Map([["b", ["football", "cooking"]]]), { interested: new Set(["cooking"]), notInterested: new Set(["football"]) });
    expect(ordered.some((candidate) => candidate.postId === "b")).toBe(false);
  });

  it("honors explicit suppression without applying boosts when personalization is disabled", async () => {
    const { context } = fakeContext();
    const updatedAt = new Date("2026-12-12T12:00:00Z");
    vi.spyOn(topicPreferenceRepository, "findForUser").mockResolvedValue([
      { topic: "football", sentiment: "notInterested", updatedAt },
      { topic: "cooking", sentiment: "interested", updatedAt },
    ]);
    vi.spyOn(topicPreferenceRepository, "likedPostTopics").mockResolvedValue([]);
    const preferences = await loadTopicPreferences(context, "viewer", false);
    expect(preferences.notInterested.has("football")).toBe(true);
    expect(preferences.interested.size).toBe(0);
    expect(applyTopicPreferences(ranked, topics, preferences).map((candidate) => candidate.postId)).toEqual(["a", "c", "d", "e", "f", "g", "h"]);
  });

  it("surfaces preference storage failures rather than returning an unrestricted feed", async () => {
    const { context } = fakeContext();
    vi.spyOn(topicPreferenceRepository, "findForUser").mockRejectedValue(new Error("storage unavailable"));
    vi.spyOn(topicPreferenceRepository, "likedPostTopics").mockResolvedValue([]);
    await expect(loadTopicPreferences(context, "viewer", true)).rejects.toThrow("storage unavailable");
  });

  it("uses the post topic first and falls back to hashtags", () => {
    expect(primaryTopicOf(cookingPost)).toBe("cooking");
    expect(primaryTopicOf({ topics: [], text: "Matchday #Football" })).toBe("football");
    expect(primaryTopicOf({ topics: [], text: "no tags" })).toBeNull();
  });

  it("prompts once for an unseen topic after the warm-up reels and respects the cooldown", () => {
    const now = new Date("2026-12-12T12:00:00Z");
    const rows = [
      { id: "1", topics: ["music"], text: "" },
      { id: "2", topics: ["comedy"], text: "" },
      { id: "3", topics: ["music"], text: "" },
      { id: "4", topics: ["cooking"], text: "" },
    ];
    const known = toTopicPreferenceSets([{ topic: "comedy", sentiment: "interested", updatedAt: new Date(now.getTime() - topicCheckInCooldownMs - 1) }], [["Music"]]);
    expect(selectTopicCheckIn(rows, known, { now, offset: 0 })).toEqual({ postId: "4", topic: "cooking" });
    expect(selectTopicCheckIn(rows, known, { now, offset: 10 })).toEqual({ postId: "4", topic: "cooking" });
    const recentlyPrompted = toTopicPreferenceSets([{ topic: "travel", sentiment: "prompted", updatedAt: new Date(now.getTime() - 60_000) }], []);
    expect(selectTopicCheckIn(rows, recentlyPrompted, { now, offset: 0 })).toBeNull();
    const everythingKnown = toTopicPreferenceSets([], [["music"], ["comedy"], ["cooking"]]);
    expect(selectTopicCheckIn(rows, everythingKnown, { now, offset: 0 })).toBeNull();
  });

  it("accepts only interested, not interested or dismissed check-in answers", () => {
    expect(topicFeedbackBodySchema.safeParse({ postId, topic: "cooking", sentiment: "notInterested" }).success).toBe(true);
    expect(topicFeedbackBodySchema.safeParse({ postId, topic: "cooking", sentiment: "prompted" }).success).toBe(false);
  });

  it("stores topic-level feedback only for a topic carried by the post", async () => {
    const { context, saved } = fakeContext();
    const record = createRecordTopicFeedbackHandler(context);
    await expect(record({ userId: "viewer", postId, topic: "#PartyRice", sentiment: "notInterested" })).resolves.toEqual({ topic: "partyrice", sentiment: "notInterested" });
    await expect(record({ userId: "viewer", postId, topic: "politics", sentiment: "interested" })).rejects.toMatchObject({ status: 422, code: "TOPIC_NOT_ON_POST" });
    expect(saved).toEqual([{ userId: "viewer", topic: "partyrice", sentiment: "notInterested" }]);
  });

  it("turns a per-post Not interested into negative feedback for the post topic", async () => {
    const { context, saved, feedback } = fakeContext();
    const record = createRecordFeedFeedbackHandler(context);
    await record({ userId: "viewer", postId, kind: "notInterested" });
    await record({ userId: "viewer", postId, kind: "hide" });
    expect(feedback.map((entry) => entry.kind)).toEqual(["notInterested", "hide"]);
    expect(saved).toEqual([{ userId: "viewer", topic: "cooking", sentiment: "notInterested" }]);
  });
});
