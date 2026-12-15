import type { InfiniteData, QueryClient, QueryFilters } from "@tanstack/react-query";
import type { Clip, Page, Post, Topic, TopicFeedbackSentiment } from "@/types";
import type { SuggestedClip } from "@/types/commerce.type";

import { sendRequestToWebappServer } from "./clientApi.service";

export const feedsService = {
  sendPostFeedback: (postId: string, kind: "notInterested" | "hide") =>
    sendRequestToWebappServer<void>("/api/v1/feeds/feedback", { method: "POST", body: { postId, kind } }),
  sendTopicFeedback: (postId: string, topic: string, sentiment: TopicFeedbackSentiment) =>
    sendRequestToWebappServer<{ readonly topic: string; readonly sentiment: TopicFeedbackSentiment }>("/api/v1/feeds/topic-feedback", { method: "POST", body: { postId, topic, sentiment } }),
  fetchForYouFeedPage: (topicId: string | null, cursor: string | null) =>
    sendRequestToWebappServer<Page<Post>>("/api/v1/feeds/for-you", { query: { topicId: topicId ?? undefined, cursor: cursor ?? undefined } }),
  fetchPopularFeedPage: (cursor: string | null) => sendRequestToWebappServer<Page<Post>>("/api/v1/feeds/popular", { query: { cursor: cursor ?? undefined } }),
  fetchFollowingFeedPage: (cursor: string | null) =>
    sendRequestToWebappServer<Page<Post>>("/api/v1/feeds/following", { query: { cursor: cursor ?? undefined } }),
  fetchSuggestedClips: () => sendRequestToWebappServer<SuggestedClip[]>("/api/v1/feeds/suggested-clips"),
  fetchSuggestedClipsPage: (cursor: string | null) => sendRequestToWebappServer<Page<Clip>>("/api/v1/clips", { query: { cursor: cursor ?? undefined } }),
  sendShowFewerClipsLikeThese: (clipIds: readonly string[]) =>
    Promise.allSettled(clipIds.map((postId) => sendRequestToWebappServer<void>("/api/v1/feeds/feedback", { method: "POST", body: { postId, kind: "less" } }))),
  fetchMyFollowedTopics: () => sendRequestToWebappServer<Topic[]>("/api/v1/users/me/topics"),
};

const postListQueries: readonly QueryFilters[] = [
  ...[["feed", "for-you"], ["feed", "following"], ["feed", "popular"], ["feed", "quotes"], ["clips", "forYou"], ["clips", "following"], ["profile", "posts"], ["profile", "clips"], ["explore", "postsForYou"], ["suggestedClipsStream"], ["suggestedVideos", "stream"], ["videos", "upNext"]].map((queryKey) => ({ queryKey })),
  { predicate: (query) => query.queryKey.length === 3 && query.queryKey[0] === "sounds" && query.queryKey[2] === "clips" },
];

type CachedPostList = InfiniteData<Page<Post | Clip>> | Page<Post | Clip> | readonly (Post | Clip)[] | undefined;

function refetchActiveEmptyPostLists(queryClient: QueryClient) {
  const activeEmptyQueries = new Map<string, readonly unknown[]>();
  for (const filters of postListQueries) {
    for (const query of queryClient.getQueryCache().findAll(filters)) {
      if (query.getObserversCount() > 0 && query.state.data === undefined) activeEmptyQueries.set(query.queryHash, query.queryKey);
    }
  }
  for (const queryKey of activeEmptyQueries.values()) {
    void queryClient.refetchQueries({ queryKey, exact: true }, { cancelRefetch: false }).catch(() => undefined);
  }
}

export async function sendPostFeedbackAndHide(queryClient: QueryClient, postId: string, kind: "notInterested" | "hide") {
  await feedsService.sendPostFeedback(postId, kind);
  const startQueryKey = ["suggestedVideos", "start", postId] as const;
  await Promise.all([...postListQueries.map((filters) => queryClient.cancelQueries(filters)), queryClient.cancelQueries({ queryKey: startQueryKey, exact: true })]);
  for (const filters of postListQueries) {
    queryClient.setQueriesData<CachedPostList>(filters, (data) => {
      if (!data) return data;
      if (Array.isArray(data)) return data.filter((post) => post.id !== postId);
      if ("pages" in data) return { ...data, pages: data.pages.map((page) => ({ ...page, data: page.data.filter((post) => post.id !== postId) })) };
      if ("data" in data) return { ...data, data: data.data.filter((post) => post.id !== postId) };
      return data;
    });
    void queryClient.invalidateQueries({ ...filters, refetchType: "none" });
  }
  queryClient.setQueryData<Post | null>(startQueryKey, null);
  refetchActiveEmptyPostLists(queryClient);
}
