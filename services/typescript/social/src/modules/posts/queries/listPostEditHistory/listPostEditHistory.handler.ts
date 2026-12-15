import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import { postRepository } from "../../repositories/post.repository.js";
import { loadPostVisibleToViewer } from "../../services/postAccess.service.js";
import type { ListPostEditHistoryQuery } from "./listPostEditHistory.query.js";

export interface PostEditHistoryEntry {
  readonly text: string;
  readonly editedAt: string;
  readonly expiresAt: string;
}

export function createListPostEditHistoryHandler(context: HandlerContext): Handler<ListPostEditHistoryQuery, readonly PostEditHistoryEntry[]> {
  return async ({ viewerId, postId }) => {
    const post = await loadPostVisibleToViewer(context, viewerId, postId);
    if (post.kind !== "post") return [];
    const rows = await postRepository.listVisibleEditHistory(context.database.client, postId, context.clock.now());
    return rows.map((row) => ({ text: row.text, editedAt: row.editedAt.toISOString(), expiresAt: row.expiresAt.toISOString() }));
  };
}
