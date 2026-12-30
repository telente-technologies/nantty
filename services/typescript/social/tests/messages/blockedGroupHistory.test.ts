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

describe("group reconnect history", () => {
  it("continues past 100 visible messages while excluding blocked senders in every batch", async () => {
    const first = Array.from({ length: 100 }, (_, index) => ({ id: String(index + 1).padStart(3, "0"), senderId: "other" }));
    const last = [{ id: "101", senderId: "other" }];
    const findMany = vi.fn().mockResolvedValueOnce(first).mockResolvedValueOnce(last);
    const db = { message: { findMany } } as unknown as Db;
    const rows = await messageRepository.listAfter(db, "group", new Date(), "000", ["blocked", "blocker"]);
    expect(rows).toHaveLength(101);
    expect(findMany).toHaveBeenCalledTimes(2);
    for (const [query] of findMany.mock.calls as unknown as [{ where: { senderId: unknown } }][]) {
      expect(query.where.senderId).toEqual({ notIn: ["blocked", "blocker"] });
    }
    expect(findMany).toHaveBeenLastCalledWith(expect.objectContaining({ where: expect.objectContaining({ id: { gt: "100" } }) }));
  });
});
