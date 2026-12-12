import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { Post } from "@/types";

import { applyTopicFeedbackToCache, topicFeedbackToastText } from "./topicCheckIn.util";

const post = (id: string, topics: readonly string[]) => ({ id, topics, topicCheckIn: id === "current" ? { topic: "cooking" } : null }) as unknown as Post;

describe("reels topic check-in cache", () => {
  const cached = { pages: [{ data: [post("current", ["cooking"]), post("next", ["Cooking"]), post("other", ["music"])], nextCursor: null }], pageParams: [undefined] };

  it("hides the prompt and drops queued reels of a topic the viewer is not interested in", () => {
    const updated = applyTopicFeedbackToCache(cached, "current", "cooking", "notInterested");
    assert.deepEqual(updated?.pages[0]?.data.map((item) => item.id), ["current", "other"]);
    assert.equal(updated?.pages[0]?.data[0]?.topicCheckIn, null);
  });

  it("keeps queued reels when the viewer is interested or dismisses", () => {
    for (const sentiment of ["interested", "dismissed"] as const) {
      const updated = applyTopicFeedbackToCache(cached, "current", "cooking", sentiment);
      assert.deepEqual(updated?.pages[0]?.data.map((item) => item.id), ["current", "next", "other"]);
      assert.equal(updated?.pages[0]?.data[0]?.topicCheckIn, null);
    }
  });

  it("only confirms answers that change recommendations", () => {
    assert.match(topicFeedbackToastText("notInterested") ?? "", /fewer/);
    assert.match(topicFeedbackToastText("interested") ?? "", /more/);
    assert.equal(topicFeedbackToastText("dismissed"), null);
  });
});
