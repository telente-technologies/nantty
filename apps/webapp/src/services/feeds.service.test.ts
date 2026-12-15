import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { QueryClient } from "@tanstack/react-query";

import { feedsService, sendPostFeedbackAndHide } from "./feeds.service";

describe("post feedback", () => {
  it("removes confirmed posts from feed and clips without changing topics or suggestions", async (t) => {
    const send = t.mock.method(feedsService, "sendPostFeedback", async () => undefined);
    const client = new QueryClient();
    const page = { data: [{ id: "post-1" }, { id: "post-2" }], nextCursor: null };
    const cached = { pages: [page], pageParams: [null] };
    const topics = [{ id: "post-1", name: "Topic" }];
    const creators = [{ id: "post-1", username: "creator" }];
    for (const key of [["feed", "for-you", null], ["clips", "following"]]) client.setQueryData(key, cached);
    client.setQueryData(["feed", "topics"], topics);
    client.setQueryData(["clips", "followingEmpty", "creators"], creators);

    await sendPostFeedbackAndHide(client, "post-1", "notInterested");

    assert.deepEqual(send.mock.calls[0]?.arguments, ["post-1", "notInterested"]);
    for (const key of [["feed", "for-you", null], ["clips", "following"]]) {
      assert.deepEqual(client.getQueryData(key), { ...cached, pages: [{ ...page, data: [{ id: "post-2" }] }] });
    }
    assert.equal(client.getQueryData(["feed", "topics"]), topics);
    assert.equal(client.getQueryData(["clips", "followingEmpty", "creators"]), creators);
  });

  it("leaves cached posts intact when feedback fails", async (t) => {
    t.mock.method(feedsService, "sendPostFeedback", async () => { throw new Error("offline"); });
    const client = new QueryClient();
    const cached = { pages: [{ data: [{ id: "post-1" }] }], pageParams: [null] };
    client.setQueryData(["clips", "forYou"], cached);

    await assert.rejects(sendPostFeedbackAndHide(client, "post-1", "notInterested"), /offline/);
    assert.equal(client.getQueryData(["clips", "forYou"]), cached);
  });

  it("does not restore a hidden clip from an older in-flight request", async (t) => {
    t.mock.method(feedsService, "sendPostFeedback", async () => undefined);
    const client = new QueryClient();
    const key = ["clips", "forYou"];
    const cached = { pages: [{ data: [{ id: "post-1" }, { id: "post-2" }] }], pageParams: [null] };
    client.setQueryData(key, cached);
    let resolveFetch: (value: typeof cached) => void = () => { throw new Error("Request not started"); };
    const fetching = client.fetchQuery({ queryKey: key, queryFn: () => new Promise<typeof cached>((resolve) => { resolveFetch = resolve; }) }).catch(() => undefined);

    await sendPostFeedbackAndHide(client, "post-1", "notInterested");
    resolveFetch(cached);
    await fetching;

    assert.deepEqual(client.getQueryData(key), { ...cached, pages: [{ data: [{ id: "post-2" }] }] });
  });

  it("removes a clip from profile and suggested listings while preserving unrelated caches", async (t) => {
    t.mock.method(feedsService, "sendPostFeedback", async () => undefined);
    const client = new QueryClient();
    const page = { data: [{ id: "post-1" }, { id: "post-2" }], nextCursor: null };
    const infinite = { pages: [page], pageParams: [null] };
    const pagedKeys = [["profile", "posts", "author"], ["profile", "clips", "author"], ["sounds", "sound-1", "clips"], ["videos", "upNext"]];
    const infiniteKeys = [["feed", "popular", null], ["explore", "postsForYou", "for_you"], ["suggestedClipsStream"], ["suggestedVideos", "stream", "post-1"]];
    for (const key of pagedKeys) client.setQueryData(key, page);
    for (const key of infiniteKeys) client.setQueryData(key, infinite);
    client.setQueryData(["suggestedVideos", "start", "post-1"], { id: "post-1" });
    const sound = { id: "post-1", title: "Sound" };
    const otherStart = { id: "post-2" };
    client.setQueryData(["sounds", "sound-1"], sound);
    client.setQueryData(["suggestedVideos", "start", "post-2"], otherStart);

    await sendPostFeedbackAndHide(client, "post-1", "notInterested");

    for (const key of pagedKeys) assert.deepEqual(client.getQueryData(key), { ...page, data: [{ id: "post-2" }] });
    for (const key of infiniteKeys) assert.deepEqual(client.getQueryData(key), { ...infinite, pages: [{ ...page, data: [{ id: "post-2" }] }] });
    assert.equal(client.getQueryData(["suggestedVideos", "start", "post-1"]), null);
    assert.equal(client.getQueryData(["suggestedVideos", "start", "post-2"]), otherStart);
    assert.equal(client.getQueryData(["sounds", "sound-1"]), sound);
  });
});
