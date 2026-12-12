import type { HandlerContext } from "../../../types/handlerContext.type.js";
import { extractHashtags } from "../../internalSources/services/hashtags.service.js";
import { topicPreferenceRepository, type TopicPreferenceRow } from "../repositories/topicPreference.repository.js";

export const topicCheckInCooldownMs = 10 * 60_000;
export const topicCheckInWarmupReels = 2;
export const interestedTopicBoostPositions = 5;

export interface TopicPreferenceSets {
  readonly interested: ReadonlySet<string>;
  readonly notInterested: ReadonlySet<string>;
  readonly known: ReadonlySet<string>;
  readonly lastPromptAt: Date | null;
}

export interface TopicCheckIn {
  readonly postId: string;
  readonly topic: string;
}

interface TopicSource {
  readonly topics: readonly string[];
  readonly text: string;
}

export const emptyTopicPreferences: TopicPreferenceSets = { interested: new Set(), notInterested: new Set(), known: new Set(), lastPromptAt: null };

export function normalizeTopic(topic: string): string {
  return topic.trim().replace(/^#/, "").toLowerCase();
}

export function topicsOf(row: TopicSource): string[] {
  return [...new Set([...row.topics.map(normalizeTopic), ...extractHashtags(row.text)].filter((topic) => topic !== ""))];
}

export function primaryTopicOf(row: TopicSource): string | null {
  return topicsOf(row)[0] ?? null;
}

export function toTopicPreferenceSets(rows: readonly TopicPreferenceRow[], engagedTopics: readonly (readonly string[])[]): TopicPreferenceSets {
  const interested = new Set<string>();
  const notInterested = new Set<string>();
  const known = new Set<string>();
  let lastPromptAt: Date | null = null;
  for (const row of rows) {
    known.add(row.topic);
    if (row.sentiment === "interested") interested.add(row.topic);
    if (row.sentiment === "notInterested") notInterested.add(row.topic);
    if (lastPromptAt === null || row.updatedAt > lastPromptAt) lastPromptAt = row.updatedAt;
  }
  for (const topics of engagedTopics) for (const topic of topics) known.add(normalizeTopic(topic));
  return { interested, notInterested, known, lastPromptAt };
}

export async function loadTopicPreferences(context: HandlerContext, viewerId: string | undefined, personalized: boolean): Promise<TopicPreferenceSets> {
  if (viewerId === undefined || !personalized) return emptyTopicPreferences;
  const db = context.database.client;
  const [rows, engaged] = await Promise.all([topicPreferenceRepository.findForUser(db, viewerId), topicPreferenceRepository.likedPostTopics(db, viewerId)]);
  return toTopicPreferenceSets(rows, engaged);
}

export function applyTopicPreferences<T extends { readonly postId: string }>(ordered: readonly T[], topicsByPostId: ReadonlyMap<string, readonly string[]>, preferences: Pick<TopicPreferenceSets, "interested" | "notInterested">): T[] {
  const matches = (postId: string, topics: ReadonlySet<string>) => topics.size > 0 && (topicsByPostId.get(postId) ?? []).some((topic) => topics.has(topic));
  const demoted = ordered.filter((candidate) => matches(candidate.postId, preferences.notInterested));
  const kept = ordered.filter((candidate) => !matches(candidate.postId, preferences.notInterested)).map((candidate, index) => ({ candidate, index, rank: index - (matches(candidate.postId, preferences.interested) ? interestedTopicBoostPositions + 0.5 : 0) }));
  kept.sort((left, right) => left.rank - right.rank || left.index - right.index);
  return [...kept.map((entry) => entry.candidate), ...demoted];
}

export function selectTopicCheckIn(rows: readonly (TopicSource & { readonly id: string })[], preferences: Pick<TopicPreferenceSets, "known" | "lastPromptAt">, options: { readonly now: Date; readonly offset: number }): TopicCheckIn | null {
  if (preferences.lastPromptAt !== null && options.now.getTime() - preferences.lastPromptAt.getTime() < topicCheckInCooldownMs) return null;
  const start = Math.max(0, topicCheckInWarmupReels - options.offset);
  for (const row of rows.slice(start)) {
    const topic = primaryTopicOf(row);
    if (topic !== null && !preferences.known.has(topic)) return { postId: row.id, topic };
  }
  return null;
}
