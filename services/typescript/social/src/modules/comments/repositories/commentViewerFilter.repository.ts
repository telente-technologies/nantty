import type { Prisma } from "../../../generated/prisma/client.js";
import type { Db } from "../../../types/database.type.js";
import { accountControlsRepository } from "../../accountControls/repositories/accountControls.repository.js";
import { blockRepository } from "../../blocks/repositories/block.repository.js";
import type { CommentRow } from "./comment.repository.js";
import { visibleTo } from "./commentVisibilityFilter.repository.js";

export async function visibleToViewer(db: Db, viewerId: string | undefined): Promise<Prisma.CommentWhereInput> {
  return { ...visibleTo(viewerId), ...await hiddenAuthorFilter(db, viewerId) };
}

export async function hiddenAuthorFilter(db: Db, viewerId: string | undefined): Promise<Prisma.CommentWhereInput> {
  if (viewerId === undefined) return {};
  const hidden = new Set([...await blockRepository.everyoneBlockedByOrBlocking(db, viewerId), ...await accountControlsRepository.mutedAccountIds(db, viewerId)]);
  return hidden.size === 0 ? {} : { authorId: { notIn: [...hidden] } };
}

export async function blockedAuthorFilter(db: Db, viewerId: string | undefined): Promise<Prisma.CommentWhereInput> {
  const blocked = viewerId === undefined ? [] : [...await blockRepository.everyoneBlockedByOrBlocking(db, viewerId)];
  return blocked.length === 0 ? {} : { authorId: { notIn: blocked } };
}

export async function withVisibleReplyCounts(db: Db, viewerId: string | undefined, rows: readonly CommentRow[]): Promise<CommentRow[]> {
  if (rows.length === 0 || viewerId === undefined) return [...rows];
  const hidden = await hiddenAuthorFilter(db, viewerId);
  if (Object.keys(hidden).length === 0) return [...rows];
  const counts = await db.comment.groupBy({
    by: ["parentCommentId"],
    where: { parentCommentId: { in: rows.map((row) => row.id) }, ...visibleTo(viewerId), ...hidden },
    _count: { _all: true },
  });
  const byParent = new Map(counts.map((row) => [row.parentCommentId, row._count._all]));
  return rows.map((row) => ({ ...row, replyCount: byParent.get(row.id) ?? 0 }));
}

export async function withoutBlockedAncestors(db: Db, viewerId: string, rows: readonly CommentRow[]): Promise<CommentRow[]> {
  const ancestors = [...new Set(rows.flatMap((row) => row.path === "" ? [] : row.path.split("/")))];
  if (ancestors.length === 0) return [...rows];
  const blocked = [...await blockRepository.everyoneBlockedByOrBlocking(db, viewerId)];
  if (blocked.length === 0) return [...rows];
  const found = await db.comment.findMany({ where: { id: { in: ancestors }, authorId: { in: blocked } }, select: { id: true } });
  const ids = new Set(found.map((row) => row.id));
  return rows.filter((row) => !row.path.split("/").some((id) => ids.has(id)));
}
