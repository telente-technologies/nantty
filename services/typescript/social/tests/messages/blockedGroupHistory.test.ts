import { describe, expect, it, vi } from "vitest";
import { messageRepository } from "../../src/modules/messages/repositories/message.repository.js";
import type { Db } from "../../src/types/database.type.js";

describe("group message history visibility", () => {
  it("excludes blocked senders in both pagination directions before applying limits", async () => {
    const findMany = vi.fn(async () => []);
    const db = { message: { findMany } } as unknown as Db;
    const now = new Date("2026-01-01T00:00:00Z");
    await messageRepository.pageNewestFirst(db, "group", now, 20, undefined, ["blocked"]);
    await messageRepository.listAfter(db, "group", now, "cursor", ["blocked"]);
    for (const [query] of findMany.mock.calls as unknown as [ { where: { conversationId: string; senderId: { notIn: string[] } } } ][]) {
      expect(query.where.conversationId).toBe("group");
      expect(query.where.senderId.notIn).toEqual(["blocked"]);
    }
    expect(findMany).toHaveBeenCalledTimes(2);
  });

  it("does not exclude other group members when there are no blocked senders", async () => {
    const findMany = vi.fn(async () => []);
    const db = { message: { findMany } } as unknown as Db;
    await messageRepository.pageNewestFirst(db, "group", new Date(), 20, undefined);
    expect(findMany).toHaveBeenCalledWith(expect.objectContaining({ where: expect.not.objectContaining({ senderId: expect.anything() }) }));
  });
});
