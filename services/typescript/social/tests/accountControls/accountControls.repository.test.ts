import { describe, expect, it, vi } from "vitest";

import { accountControlsRepository } from "../../src/modules/accountControls/repositories/accountControls.repository.js";
import type { Db } from "../../src/types/database.type.js";

describe("account controls repository", () => {
  it("loads only the authenticated viewer's muted author ids", async () => {
    const findMany = vi.fn(async () => [{ mutedId: "creator-a" }, { mutedId: "creator-b" }]);
    const db = { mutedAccount: { findMany } } as unknown as Db;
    const muted = await accountControlsRepository.mutedAccountIds(db, "viewer");
    expect([...muted]).toEqual(["creator-a", "creator-b"]);
    expect(findMany).toHaveBeenCalledWith({ where: { muterId: "viewer" }, select: { mutedId: true } });
  });

  it("scopes personal lists to their owner when resolving membership", async () => {
    const findFirst = vi.fn(async () => ({ id: "list-id" }));
    const createMany = vi.fn(async () => ({ count: 1 }));
    const db = { accountList: { findFirst }, accountListMember: { createMany } } as unknown as Db;
    expect(await accountControlsRepository.addListMember(db, "owner-id", "list-id", "account-id")).toBe(true);
    expect(findFirst).toHaveBeenCalledWith({ where: { id: "list-id", ownerId: "owner-id" }, select: { id: true } });
    expect(createMany).toHaveBeenCalledWith({ data: [{ listId: "list-id", accountId: "account-id" }], skipDuplicates: true });
  });
});
