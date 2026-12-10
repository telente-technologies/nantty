import type { Db } from "../../../types/database.type.js";

export const accountControlsRepository = {
  isMuted: async (db: Db, muterId: string, mutedId: string) =>
    (await db.mutedAccount.findUnique({ where: { muterId_mutedId: { muterId, mutedId } }, select: { muterId: true } })) !== null,

  mutedAccountIds: async (db: Db, muterId: string) => {
    const rows = await db.mutedAccount.findMany({ where: { muterId }, select: { mutedId: true } });
    return new Set(rows.map((row) => row.mutedId));
  },

  setMuted: (db: Db, muterId: string, mutedId: string) =>
    db.mutedAccount.createMany({ data: [{ muterId, mutedId }], skipDuplicates: true }),

  unsetMuted: (db: Db, muterId: string, mutedId: string) =>
    db.mutedAccount.deleteMany({ where: { muterId, mutedId } }),

  listForOwner: (db: Db, ownerId: string) =>
    db.accountList.findMany({ where: { ownerId }, orderBy: [{ createdAt: "asc" }, { id: "asc" }], include: { members: { select: { accountId: true } } } }),

  findListByName: (db: Db, ownerId: string, nameKey: string) =>
    db.accountList.findUnique({ where: { ownerId_nameKey: { ownerId, nameKey } }, select: { id: true } }),

  createList: (db: Db, ownerId: string, name: string, nameKey: string) =>
    db.accountList.create({ data: { ownerId, name, nameKey }, include: { members: { select: { accountId: true } } } }),

  addListMember: async (db: Db, ownerId: string, listId: string, accountId: string) => {
    const list = await db.accountList.findFirst({ where: { id: listId, ownerId }, select: { id: true } });
    if (list === null) return false;
    await db.accountListMember.createMany({ data: [{ listId, accountId }], skipDuplicates: true });
    return true;
  },

  removeListMember: async (db: Db, ownerId: string, listId: string, accountId: string) => {
    const list = await db.accountList.findFirst({ where: { id: listId, ownerId }, select: { id: true } });
    if (list === null) return false;
    await db.accountListMember.deleteMany({ where: { listId, accountId } });
    return true;
  },
};
