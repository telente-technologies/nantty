import { describe, expect, it } from "@jest/globals";

import type { Post } from "@/types";
import { applyTopicFeedbackToCache } from "@/utils/topicCheckIn.util";

const post = (id: string, topics: readonly string[]) => ({ id, topics, topicCheckIn: id === "current" ? { topic: "cooking" } : null }) as unknown as Post;

describe("reels topic check-in cache", () => {
  const cached = { pages: [{ data: [post("current", ["cooking"]), post("next", ["Cooking"]), post("other", ["music"])], nextCursor: null }], pageParams: [undefined] };

  it("hides the prompt and drops queued reels of a rejected topic", () => {
    const updated = applyTopicFeedbackToCache(cached, "current", "cooking", "notInterested");
    expect(updated?.pages[0]?.data.map((item) => item.id)).toEqual(["current", "other"]);
    expect(updated?.pages[0]?.data[0]?.topicCheckIn).toBeNull();
  });

  it("keeps queued reels when the viewer is interested", () => {
    expect(applyTopicFeedbackToCache(cached, "current", "cooking", "interested")?.pages[0]?.data.map((item) => item.id)).toEqual(["current", "next", "other"]);
  });
});
