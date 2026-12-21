import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import { postRepository } from "../../repositories/post.repository.js";
import { loadPostVisibleToViewer } from "../../services/postAccess.service.js";
import { assertViewerMayReadConversation } from "../../services/postSubscriberAccess.service.js";
import type { ListPostEditHistoryQuery } from "./listPostEditHistory.query.js";

export interface PostEditHistoryEntry {
  readonly text: string;
  readonly editedAt: string;
  readonly expiresAt: string;
}

export function createListPostEditHistoryHandler(context: HandlerContext): Handler<ListPostEditHistoryQuery, readonly PostEditHistoryEntry[]> {
  return async ({ viewerId, postId }) => {
    const post = await loadPostVisibleToViewer(context, viewerId, postId);
    await assertViewerMayReadConversation(context, viewerId, post);
    if (post.kind !== "post") return [];
    const now = context.clock.now();
    const rows = await postRepository.listVisibleEditHistory(context.database.client, postId, now);
    return rows.filter((row) => row.expiresAt > now).map((row) => ({ text: row.text, editedAt: row.editedAt.toISOString(), expiresAt: row.expiresAt.toISOString() }));
  };
}
