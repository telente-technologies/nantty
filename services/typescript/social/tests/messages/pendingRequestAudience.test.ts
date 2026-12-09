import { describe, expect, it, vi } from "vitest";

import { createSendMessageHandler } from "../../src/modules/messages/commands/sendMessage/sendMessage.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

type Audience = "everyone" | "following" | "followers" | "nobody";
type Folder = "chats" | "requests" | "spam";

function setup(options: { audience: Audience; recipientFolder?: Folder; senderFolder?: Folder; recipientFollows?: boolean; senderFollows?: boolean }) {
  const sender = { accountId: "sender", inboxFolder: options.senderFolder ?? "chats", leftAt: null };
  const recipient = { accountId: "recipient", inboxFolder: options.recipientFolder ?? "requests", leftAt: null };
  const conversation = { id: "c1", kind: "direct", members: [sender, recipient], disappearingMessagesSeconds: null };
  const reachedCreate = new Error("reached message creation");
  const create = vi.fn(async () => { throw reachedCreate; });
  const db = {
    conversation: { findUnique: async () => conversation },
    conversationMember: { findUnique: async () => recipient },
    block: { count: async () => 0 },
    chatDeviceKey: { findUnique: async () => ({}) },
    chatSettings: { findUnique: async () => ({ messageRequestsFrom: options.audience }) },
    follow: { findUnique: async ({ where }: { where: { followerId_followeeId: { followerId: string } } }) => {
      const follows = where.followerId_followeeId.followerId === "recipient" ? options.recipientFollows : options.senderFollows;
      return follows ? { state: "accepted" } : null;
    } },
    message: { count: async () => 1, create },
  };
  const context = {
    database: { client: db, transaction: async (callback: (transaction: typeof db) => Promise<unknown>) => callback(db) },
    directory: { findUserSummaries: async () => new Map() },
    clock: { now: () => new Date("2026-01-01T00:00:00Z") },
  } as unknown as HandlerContext;
  const send = () => createSendMessageHandler(context)({
    senderId: "sender", conversationId: "c1", idempotencyKey: undefined, mentions: undefined,
    message: { kind: "text", encryption: { deviceId: "device", ciphertext: "sealed" }, media: undefined, linkPreview: undefined },
  });
  return { send, create, reachedCreate };
}

describe("sending to existing message requests", () => {
  it.each(["requests", "spam"] as const)("refuses new messages to a %s request after the audience is narrowed", async (recipientFolder) => {
    const { send, create } = setup({ audience: "nobody", recipientFolder });
    await expect(send()).rejects.toMatchObject({ status: 403, code: "MESSAGE_REQUESTS_CLOSED" });
    expect(create).not.toHaveBeenCalled();
  });

  it("uses the current accepted follow relationship for followers-only requests", async () => {
    const denied = setup({ audience: "followers" });
    await expect(denied.send()).rejects.toMatchObject({ code: "MESSAGE_REQUESTS_CLOSED" });
    expect(denied.create).not.toHaveBeenCalled();

    const allowed = setup({ audience: "followers", senderFollows: true });
    await expect(allowed.send()).rejects.toBe(allowed.reachedCreate);
  });

  it("keeps the existing trusted-follow and accepted-chat behavior", async () => {
    const trusted = setup({ audience: "nobody", recipientFollows: true });
    await expect(trusted.send()).rejects.toBe(trusted.reachedCreate);
    const accepted = setup({ audience: "nobody", recipientFolder: "chats" });
    await expect(accepted.send()).rejects.toBe(accepted.reachedCreate);
    const reply = setup({ audience: "nobody", senderFolder: "requests", recipientFolder: "chats" });
    await expect(reply.send()).rejects.toBe(reply.reachedCreate);
  });
});
