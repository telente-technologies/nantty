import { forbidden } from "../../../errors/social.error.js";
import type { Db } from "../../../types/database.type.js";

export async function requireUnblockedGroup(db: Db, memberIds: readonly string[], code: "GROUP_MEMBERS_BLOCKED" | "MESSAGE_NOT_ALLOWED"): Promise<void> {
  const ids = [...new Set(memberIds)];
  if (ids.length < 2) return;
  const count = await db.block.count({ where: { blockerId: { in: ids }, blockedId: { in: ids } } });
  if (count > 0) throw forbidden(code, "This group action is unavailable because accounts in the group have blocked each other.");
}

export async function requireUnblockedGroupAdditions(db: Db, currentMemberIds: readonly string[], addedMemberIds: readonly string[]): Promise<void> {
  const additions = [...new Set(addedMemberIds)];
  if (additions.length === 0) return;
  const members = [...new Set([...currentMemberIds, ...additions])];
  const count = await db.block.count({ where: { OR: [
    { blockerId: { in: additions }, blockedId: { in: members } },
    { blockerId: { in: members }, blockedId: { in: additions } },
  ] } });
  if (count > 0) throw forbidden("GROUP_MEMBERS_BLOCKED", "This group action is unavailable because an added account has blocked or is blocked by another member.");
}
