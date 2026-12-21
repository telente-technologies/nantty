import type { InfiniteData, QueryClient, QueryFilters } from "@tanstack/react-query";

import type { ID, Page, Post, TopicFeedbackSentiment } from "@/types";

import { api } from "../core/apiClient.service";

export type FeedFeedbackType = "hide" | "not_interested";

export const feedFeedbackService = {
  sendFeedFeedbackForPost: (postId: ID, type: FeedFeedbackType) => api.post<void>("/api/v1/feeds/feedback", { postId, kind: type === "not_interested" ? "notInterested" : "hide" }),
  sendTopicFeedback: (postId: ID, topic: string, sentiment: TopicFeedbackSentiment) => api.post<{ readonly topic: string; readonly sentiment: TopicFeedbackSentiment }>("/api/v1/feeds/topic-feedback", { postId, topic, sentiment }),
};

const postListQueries: readonly QueryFilters[] = [
  ...[["feed", "for-you"], ["feed", "following"], ["feed", "quotes"], ["clips", "forYou"], ["clips", "following"], ["explore", "postsForYou"], ["suggestedClipsStream"], ["suggestedVideos", "stream"], ["sound-clips"]].map((queryKey) => ({ queryKey })),
  { predicate: (query) => query.queryKey.length === 4 && query.queryKey[0] === "users" && query.queryKey[2] === "posts" },
];

type CachedFeedData = InfiniteData<Page<Post>> | Page<Post> | readonly Post[] | undefined;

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

const removePostFromCachedFeedData = (data: CachedFeedData, postId: ID): CachedFeedData => {
  if (!data) return data;
  if (Array.isArray(data)) return data.filter((post) => post.id !== postId);
  if ("pages" in data) return { ...data, pages: data.pages.map((page) => ({ ...page, data: page.data.filter((post) => post.id !== postId) })) };
  if ("data" in data) return { ...data, data: data.data.filter((post) => post.id !== postId) };
  return data;
};

export async function sendFeedFeedbackAndHidePost(queryClient: QueryClient, postId: ID, type: FeedFeedbackType) {
  await feedFeedbackService.sendFeedFeedbackForPost(postId, type);
  const startQueryKey = ["suggestedVideos", "start", postId] as const;
  await Promise.all([...postListQueries.map((filters) => queryClient.cancelQueries(filters)), queryClient.cancelQueries({ queryKey: startQueryKey, exact: true })]);
  postListQueries.forEach((filters) =>
    queryClient.setQueriesData<CachedFeedData>(filters, (data) => removePostFromCachedFeedData(data, postId)),
  );
  queryClient.setQueryData<Post | null>(startQueryKey, null);
  refetchActiveEmptyPostLists(queryClient);
}
