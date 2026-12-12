import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import { postRepository } from "../../../posts/repositories/post.repository.js";
import { feedRepository } from "../../repositories/feed.repository.js";
import { topicPreferenceRepository } from "../../repositories/topicPreference.repository.js";
import { primaryTopicOf } from "../../services/topicPreferences.service.js";
import type { RecordFeedFeedbackCommand } from "./recordFeedFeedback.command.js";

export function createRecordFeedFeedbackHandler(context: HandlerContext): Handler<RecordFeedFeedbackCommand, void> {
  return async ({ userId, postId, kind }) => {
    const db = context.database.client;
    await feedRepository.recordFeedback(db, userId, postId, kind);
    if (kind !== "notInterested") return;
    const post = await postRepository.findById(db, postId);
    const topic = post === null ? null : primaryTopicOf(post);
    if (topic !== null) await topicPreferenceRepository.save(db, userId, topic, "notInterested");
  };
}
