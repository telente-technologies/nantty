import { QueryClient, QueryObserver } from "@tanstack/react-query";

import { api } from "../core/apiClient.service";
import { sendFeedFeedbackAndHidePost } from "../feed/feedFeedback.service";

jest.mock("../core/apiClient.service", () => ({ api: { post: jest.fn() } }));

const post = api.post as jest.Mock;

const createQueryClient = () => new QueryClient({ defaultOptions: { queries: { gcTime: 0 } } });

describe("feed feedback", () => {
  beforeEach(() => post.mockReset());

  it("hides confirmed feedback from feed and clips without changing creator suggestions", async () => {
    post.mockResolvedValue(undefined);
    const client = createQueryClient();
    const page = { data: [{ id: "post-1" }, { id: "post-2" }], nextCursor: null };
    const suggestions = { data: [{ id: "post-1", user: { id: "user-1" } }] };
    client.setQueryData(["feed", "for-you"], { pages: [page], pageParams: [undefined] });
    client.setQueryData(["clips", "forYou"], { pages: [page], pageParams: [undefined] });
    client.setQueryData(["clips", "followingEmpty", "creators"], suggestions);

    await sendFeedFeedbackAndHidePost(client, "post-1", "not_interested");

    expect(post).toHaveBeenCalledWith("/api/v1/feeds/feedback", { postId: "post-1", kind: "notInterested" });
    for (const key of [["feed", "for-you"], ["clips", "forYou"]]) {
      expect(client.getQueryData(key)).toEqual({ pages: [{ ...page, data: [{ id: "post-2" }] }], pageParams: [undefined] });
    }
    expect(client.getQueryData(["suggestedVideos", "start", "post-1"])).toBeNull();
    expect(client.getQueryData(["clips", "followingEmpty", "creators"])).toBe(suggestions);
  });

  it("does not undo a successful concurrent hide when another request fails", async () => {
    let rejectFirst: (error: Error) => void = () => { throw new Error("Request not started"); };
    post.mockImplementationOnce(() => new Promise((_, reject) => { rejectFirst = reject; }));
    post.mockResolvedValueOnce(undefined);
    const client = createQueryClient();
    client.setQueryData(["feed", "for-you"], { pages: [{ data: [{ id: "post-1" }, { id: "post-2" }] }], pageParams: [undefined] });

    const first = sendFeedFeedbackAndHidePost(client, "post-1", "hide");
    const firstFailure = expect(first).rejects.toThrow("offline");
    await sendFeedFeedbackAndHidePost(client, "post-2", "hide");
    rejectFirst(new Error("offline"));
    await firstFailure;

    expect(client.getQueryData(["feed", "for-you"])).toEqual({ pages: [{ data: [{ id: "post-1" }] }], pageParams: [undefined] });
  });

  it("preserves unrelated data and cancels an older in-flight request", async () => {
    post.mockResolvedValue(undefined);
    const client = createQueryClient();
    const key = ["feed", "following"];
    const original = { pages: [{ data: [{ id: "post-1" }, { id: "post-2" }] }], pageParams: [null] };
    const topics = [{ id: "post-1", name: "Topic" }];
    client.setQueryData(key, original);
    client.setQueryData(["feed", "topics"], topics);
    let resolveFetch: (value: typeof original) => void = () => { throw new Error("Request not started"); };
    const fetching = client.fetchQuery({ queryKey: key, queryFn: () => new Promise<typeof original>((resolve) => { resolveFetch = resolve; }) }).catch(() => undefined);

    await sendFeedFeedbackAndHidePost(client, "post-1", "hide");
    resolveFetch(original);
    await fetching;

    expect(client.getQueryData(key)).toEqual({ ...original, pages: [{ data: [{ id: "post-2" }] }] });
    expect(client.getQueryData(["feed", "topics"])).toBe(topics);
  });

  it("restarts an active empty list query after hiding its starting post", async () => {
    post.mockResolvedValue(undefined);
    const client = createQueryClient();
    const key = ["suggestedVideos", "stream", "clip-1"];
    type StreamData = { pages: Array<{ data: Array<{ id: string }> }> };
    const results: Array<(value: StreamData) => void> = [];
    let fetchCount = 0;
    const observer = new QueryObserver<StreamData>(client, {
      queryKey: key,
      retry: false,
      queryFn: () => {
        fetchCount += 1;
        return new Promise((resolve) => results.push(resolve));
      },
    });
    const unsubscribe = observer.subscribe(() => undefined);
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(fetchCount).toBe(1);

    await sendFeedFeedbackAndHidePost(client, "clip-1", "hide");
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(fetchCount).toBe(2);
    results[1]!({ pages: [{ data: [{ id: "clip-2" }] }] });
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(client.getQueryData(key)).toEqual({ pages: [{ data: [{ id: "clip-2" }] }] });
    unsubscribe();
  });

  it("leaves all cached posts intact when feedback fails", async () => {
    post.mockRejectedValue(new Error("offline"));
    const client = createQueryClient();
    const page = { data: [{ id: "post-1" }] };
    client.setQueryData(["feed", "for-you"], page);
    client.setQueryData(["clips", "forYou"], page);

    await expect(sendFeedFeedbackAndHidePost(client, "post-1", "hide")).rejects.toThrow("offline");
    expect(client.getQueryData(["feed", "for-you"])).toBe(page);
    expect(client.getQueryData(["clips", "forYou"])).toBe(page);
  });

  it("removes clips from profile, explore and suggested listings without changing unrelated caches", async () => {
    post.mockResolvedValue(undefined);
    const client = createQueryClient();
    const page = { data: [{ id: "post-1" }, { id: "post-2" }], nextCursor: null };
    const infinite = { pages: [page], pageParams: [null] };
    const listKeys = [["explore", "postsForYou", "for_you"], ["suggestedClipsStream"], ["suggestedVideos", "stream", "post-1"], ["sound-clips", "sound-1"]];
    for (const key of listKeys) client.setQueryData(key, infinite);
    client.setQueryData(["users", "author", "posts", "public"], page);
    client.setQueryData(["users", "author", "posts", "subscribers"], page);
    client.setQueryData(["suggestedVideos", "start", "post-1"], { id: "post-1" });
    const otherStart = { id: "post-2" };
    const profile = { id: "post-1", username: "author" };
    client.setQueryData(["suggestedVideos", "start", "post-2"], otherStart);
    client.setQueryData(["users", "author"], profile);

    await sendFeedFeedbackAndHidePost(client, "post-1", "not_interested");

    for (const key of listKeys) expect(client.getQueryData(key)).toEqual({ ...infinite, pages: [{ ...page, data: [{ id: "post-2" }] }] });
    for (const visibility of ["public", "subscribers"]) expect(client.getQueryData(["users", "author", "posts", visibility])).toEqual({ ...page, data: [{ id: "post-2" }] });
    expect(client.getQueryData(["suggestedVideos", "start", "post-1"])).toBeNull();
    expect(client.getQueryData(["suggestedVideos", "start", "post-2"])).toBe(otherStart);
    expect(client.getQueryData(["users", "author"])).toBe(profile);
  });
});
