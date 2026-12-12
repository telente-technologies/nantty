export type TopicFeedbackSentiment = "interested" | "notInterested" | "dismissed";

export interface RecordTopicFeedbackCommand {
  readonly userId: string;
  readonly postId: string;
  readonly topic: string;
  readonly sentiment: TopicFeedbackSentiment;
}

export interface TopicFeedbackResult {
  readonly topic: string;
  readonly sentiment: TopicFeedbackSentiment;
}
