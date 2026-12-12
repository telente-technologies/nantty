import { unprocessable } from "../../../../errors/social.error.js";
import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import { loadPostVisibleToViewer } from "../../../posts/services/postAccess.service.js";
import { topicPreferenceRepository } from "../../repositories/topicPreference.repository.js";
import { normalizeTopic, topicsOf } from "../../services/topicPreferences.service.js";
import type { RecordTopicFeedbackCommand, TopicFeedbackResult } from "./recordTopicFeedback.command.js";

export function createRecordTopicFeedbackHandler(context: HandlerContext): Handler<RecordTopicFeedbackCommand, TopicFeedbackResult> {
  return async ({ userId, postId, topic, sentiment }) => {
    const post = await loadPostVisibleToViewer(context, userId, postId);
    const normalized = normalizeTopic(topic);
    if (!topicsOf(post).includes(normalized)) throw unprocessable("TOPIC_NOT_ON_POST", "That topic isn't part of this video.");
    await topicPreferenceRepository.save(context.database.client, userId, normalized, sentiment);
    return { topic: normalized, sentiment };
  };
}
