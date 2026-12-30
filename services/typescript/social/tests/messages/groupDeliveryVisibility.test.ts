import { describe, expect, it, vi } from "vitest";
import { applyMessageDelivery } from "../../src/modules/messages/services/messageDelivery.service.js";
import type { DeliveryRequest } from "../../src/modules/messages/services/messageDelivery.service.js";
import type { Db } from "../../src/types/database.type.js";

describe("group message delivery", () => {
  it("keeps unrelated recipients while excluding a blocked peer from delivery and unread counts", async () => {
    const updateMany = vi.fn(async () => ({ count: 1 }));
    const db = {
      block: { findMany: vi.fn(async () => [{ blockerId: "blocked", blockedId: "sender" }]) },
      conversation: { update: vi.fn(async () => ({})) },
      conversationMember: { updateMany },
      chatSettings: { findMany: vi.fn(async () => []) },
    } as unknown as Db;
    const request = {
      conversation: { id: "group", kind: "group", members: [
        { accountId: "sender", inboxFolder: "chats" },
        { accountId: "blocked", inboxFolder: "chats" },
        { accountId: "other", inboxFolder: "chats", mutedAlways: false, mutedUntil: null },
      ] },
      message: { id: "message", senderId: "sender", kind: "text", createdAt: new Date("2026-01-01T00:00:00Z") },
      mentions: { userIdsToNotify: ["blocked", "other"], mentionsAll: false },
      isNewConversation: false, now: new Date("2026-01-01T00:00:00Z"),
      messageEnvelope: { senderId: "sender" }, actor: { id: "sender", name: "Sender" },
    } as unknown as DeliveryRequest;
    const events = await applyMessageDelivery(db, request);
    expect(updateMany).toHaveBeenCalledWith(expect.objectContaining({
      where: expect.objectContaining({ accountId: { in: ["other"] } }),
    }));
    const created = events.find((event) => event.eventType === "message.created");
    expect(created?.data).toMatchObject({ recipientIds: ["other"] });
    const mentions = events.filter((event) => event.eventType === "mention.created");
    expect(mentions).toHaveLength(1);
    expect(mentions[0]?.data).toMatchObject({ recipientUserId: "other" });
  });
});
