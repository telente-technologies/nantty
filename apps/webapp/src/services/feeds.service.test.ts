import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { QueryClient, QueryObserver } from "@tanstack/react-query";

import { sendPostFeedbackAndHide } from "./feeds.service";
import { resolveSuggestedVideoStartState, suggestedVideoStartQueryFn } from "../utils/suggestedVideoStart.util";

const originalFetch = globalThis.fetch;
const page = { data: [{ id: "post-1" }, { id: "post-2" }], nextCursor: null };
const infinite = { pages: [page], pageParams: [null] };

afterEach(() => {
  globalThis.fetch = originalFetch;
});

describe("suggested videos starting clip feedback", () => {
  it("continues the stream after hiding its starting clip and does not restore it on refetch", async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { gcTime: 0 } } });
    const queryKey = ["suggestedVideos", "start", "clip-1"];
    queryClient.setQueryData(queryKey, null);
    let fetchCount = 0;
    const fetchStart = async () => {
      fetchCount += 1;
      return { id: "clip-1" };
    };
    const queryFn = suggestedVideoStartQueryFn(() => queryClient.getQueryData<{ id: string } | null>(queryKey), fetchStart);

    assert.equal(await queryClient.fetchQuery({ queryKey, queryFn }), null);
    await queryClient.refetchQueries({ queryKey, exact: true, type: "all" });
    const state = resolveSuggestedVideoStartState({
      data: queryClient.getQueryData<{ id: string } | null>(queryKey),
      startClip: null,
      startIdIsValid: true,
      isError: false,
      isSuccess: true,
      canContinueWithoutStartClip: false,
    });

    assert.deepEqual(state, { feedbackHidStartClip: true, startClipUnavailable: false, streamEnabled: true });
    assert.equal(queryClient.getQueryData(queryKey), null);
    assert.equal(fetchCount, 0);
    queryClient.clear();
  });

  it("keeps invalid, failed, and non-video starting posts on the unavailable state", () => {
    const unavailable = resolveSuggestedVideoStartState({
      data: { id: "post-1" },
      startClip: null,
      startIdIsValid: true,
      isError: false,
      isSuccess: true,
      canContinueWithoutStartClip: false,
    });
    const failed = resolveSuggestedVideoStartState({
      data: undefined,
      startClip: null,
      startIdIsValid: true,
      isError: true,
      isSuccess: false,
      canContinueWithoutStartClip: false,
    });
    const invalid = resolveSuggestedVideoStartState({
      data: undefined,
      startClip: null,
      startIdIsValid: false,
      isError: false,
      isSuccess: false,
      canContinueWithoutStartClip: false,
    });

    assert.equal(unavailable.startClipUnavailable, true);
    assert.equal(failed.startClipUnavailable, true);
    assert.equal(invalid.startClipUnavailable, true);
  });
});

describe("post feedback", () => {
  it("removes confirmed posts from feed and Reels without changing topics or creator suggestions", async () => {
    let request: RequestInit | undefined;
    globalThis.fetch = (async (_input: RequestInfo | URL, init?: RequestInit) => {
      request = init;
      return new Response(null, { status: 204 });
    }) as typeof fetch;
    const client = new QueryClient();
    const keys = [["feed", "for-you", null], ["feed", "following", null], ["clips", "forYou"], ["clips", "following"], ["suggestedClipsStream"]];
    for (const key of keys) client.setQueryData(key, infinite);
    client.setQueryData(["profile", "posts", "author"], page);
    client.setQueryData(["sounds", "sound", "clips"], page.data);
    const otherSuggestedStart = { id: "post-2" };
    client.setQueryData(["suggestedVideos", "start", "post-2"], otherSuggestedStart);
    const topics = [{ id: "post-1", name: "Topic" }];
    const suggestions = { data: [{ id: "post-1" }] };
    client.setQueryData(["feed", "topics"], topics);
    client.setQueryData(["clips", "followingEmpty", "creators"], suggestions);

    await sendPostFeedbackAndHide(client, "post-1", "notInterested");

    assert.deepEqual(JSON.parse(String(request?.body)), { postId: "post-1", kind: "notInterested" });
    for (const key of keys) assert.deepEqual(client.getQueryData(key), { ...infinite, pages: [{ ...page, data: [{ id: "post-2" }] }] });
    assert.deepEqual(client.getQueryData(["profile", "posts", "author"]), { ...page, data: [{ id: "post-2" }] });
    assert.deepEqual(client.getQueryData(["sounds", "sound", "clips"]), [{ id: "post-2" }]);
    assert.equal(client.getQueryData(["suggestedVideos", "start", "post-1"]), null);
    assert.strictEqual(client.getQueryData(["suggestedVideos", "start", "post-2"]), otherSuggestedStart);
    assert.strictEqual(client.getQueryData(["feed", "topics"]), topics);
    assert.strictEqual(client.getQueryData(["clips", "followingEmpty", "creators"]), suggestions);
  });

  it("leaves caches unchanged when feedback fails", async () => {
    globalThis.fetch = (async () => new Response(JSON.stringify({ message: "offline" }), { status: 500, headers: { "content-type": "application/json" } })) as typeof fetch;
    const client = new QueryClient();
    client.setQueryData(["feed", "for-you"], infinite);
    client.setQueryData(["clips", "forYou"], infinite);

    await assert.rejects(sendPostFeedbackAndHide(client, "post-1", "hide"));
    assert.strictEqual(client.getQueryData(["feed", "for-you"]), infinite);
    assert.strictEqual(client.getQueryData(["clips", "forYou"]), infinite);
  });

  it("does not allow an older in-flight request to restore a hidden post", async () => {
    globalThis.fetch = (async () => new Response(null, { status: 204 })) as typeof fetch;
    const client = new QueryClient();
    const key = ["feed", "following"];
    client.setQueryData(key, infinite);
    let resolveFetch: (value: typeof infinite) => void = () => { throw new Error("Request not started"); };
    const fetching = client.fetchQuery({ queryKey: key, queryFn: () => new Promise<typeof infinite>((resolve) => { resolveFetch = resolve; }) }).catch(() => undefined);

    await sendPostFeedbackAndHide(client, "post-1", "hide");
    resolveFetch(infinite);
    await fetching;

    assert.deepEqual(client.getQueryData(key), { ...infinite, pages: [{ ...page, data: [{ id: "post-2" }] }] });
  });

  it("restarts an active empty list query after hiding its starting post", async () => {
    globalThis.fetch = (async () => new Response(null, { status: 204 })) as typeof fetch;
    const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
    const key = ["suggestedVideos", "stream", "clip-1"];
    const results: Array<(value: typeof infinite) => void> = [];
    let fetchCount = 0;
    const observer = new QueryObserver(client, {
      queryKey: key,
      queryFn: () => {
        fetchCount += 1;
        return new Promise((resolve) => results.push(resolve));
      },
    });
    const unsubscribe = observer.subscribe(() => undefined);
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.equal(fetchCount, 1);

    await sendPostFeedbackAndHide(client, "clip-1", "hide");
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.equal(fetchCount, 2);
    results[1]!(infinite);
    await new Promise((resolve) => setTimeout(resolve, 0));
    assert.deepEqual(client.getQueryData(key), infinite);
    unsubscribe();
  });
});
