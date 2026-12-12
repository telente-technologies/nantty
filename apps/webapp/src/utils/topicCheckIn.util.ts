import type { Page, Post, TopicFeedbackSentiment } from "@/types";

export interface InfinitePostPages {
  readonly pages: readonly Page<Post>[];
  readonly pageParams: readonly unknown[];
}

export function topicFeedbackToastText(sentiment: TopicFeedbackSentiment): string | null {
  if (sentiment === "interested") return "We'll show you more videos like this.";
  if (sentiment === "notInterested") return "We'll show you fewer videos like this.";
  return null;
}

export function applyTopicFeedbackToPosts(posts: readonly Post[], answeredPostId: string, topic: string, sentiment: TopicFeedbackSentiment): Post[] {
  return posts.flatMap((post) => {
    if (post.id === answeredPostId) return [{ ...post, topicCheckIn: null }];
    if (sentiment === "notInterested" && (post.topics ?? []).some((candidate) => candidate.toLowerCase() === topic)) return [];
    return [post];
  });
}

export function applyTopicFeedbackToCache(data: InfinitePostPages | undefined, answeredPostId: string, topic: string, sentiment: TopicFeedbackSentiment): InfinitePostPages | undefined {
  if (data === undefined || !Array.isArray(data.pages)) return data;
  return { ...data, pages: data.pages.map((page) => ({ ...page, data: applyTopicFeedbackToPosts(page.data, answeredPostId, topic, sentiment) })) };
}
