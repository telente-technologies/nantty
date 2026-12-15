import { forbidden } from "../../../errors/social.error.js";
import type { Db } from "../../../types/database.type.js";

export async function requireUnblockedGroup(db: Db, memberIds: readonly string[], code: "GROUP_MEMBERS_BLOCKED" | "MESSAGE_NOT_ALLOWED"): Promise<void> {
  const ids = [...new Set(memberIds)];
  if (ids.length < 2) return;
  const count = await db.block.count({ where: { blockerId: { in: ids }, blockedId: { in: ids } } });
  if (count > 0) throw forbidden(code, "This group action is unavailable because accounts in the group have blocked each other.");
}
