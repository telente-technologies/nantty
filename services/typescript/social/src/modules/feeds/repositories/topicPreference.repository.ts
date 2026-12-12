import type { Db } from "../../../types/database.type.js";

export type TopicSentiment = "interested" | "notInterested" | "dismissed" | "prompted";

export interface TopicPreferenceRow {
  readonly topic: string;
  readonly sentiment: string;
  readonly updatedAt: Date;
}

export const topicPreferenceRepository = {
  findForUser: (db: Db, userId: string): Promise<TopicPreferenceRow[]> =>
    db.topicPreference.findMany({ where: { userId }, select: { topic: true, sentiment: true, updatedAt: true }, orderBy: { updatedAt: "desc" }, take: 500 }),

  save: (db: Db, userId: string, topic: string, sentiment: Exclude<TopicSentiment, "prompted">) =>
    db.topicPreference.upsert({ where: { userId_topic: { userId, topic } }, create: { userId, topic, sentiment }, update: { sentiment } }),

  recordPrompt: (db: Db, userId: string, topic: string, now: Date) =>
    db.topicPreference.createMany({ data: [{ userId, topic, sentiment: "prompted", createdAt: now, updatedAt: now }], skipDuplicates: true }),

  likedPostTopics: async (db: Db, userId: string): Promise<string[][]> => {
    const likes = await db.postLike.findMany({ where: { userId }, select: { post: { select: { topics: true } } }, orderBy: { createdAt: "desc" }, take: 200 });
    return likes.map((like) => like.post.topics);
  },
};
