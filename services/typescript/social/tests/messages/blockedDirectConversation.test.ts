import { describe, expect, it, vi } from "vitest";

import { createStartDirectConversationHandler } from "../../src/modules/conversations/commands/startDirectConversation/startDirectConversation.handler.js";
import { createSendMessageHandler } from "../../src/modules/messages/commands/sendMessage/sendMessage.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

type Pair = { blockerId: string; blockedId: string };

function setup(blocks: Pair[], peerLeft: boolean) {
  const sender = { accountId: "sender", role: "member", leftAt: null };
  const peer = { accountId: "peer", role: "member", leftAt: null };
  const conversation = { id: "c1", kind: "direct", directKey: "peer:sender", members: peerLeft ? [sender] : [sender, peer] };
  const reachedDevice = new Error("reached device check");
  const upsert = vi.fn();
  const device = vi.fn(async (): Promise<object> => { throw reachedDevice; });
  const db = {
    block: { count: async ({ where }: { where: { OR: Pair[] } }) => blocks.filter((block) => where.OR.some((pair) => pair.blockerId === block.blockerId && pair.blockedId === block.blockedId)).length },
    conversation: { findUnique: async () => conversation },
    conversationMember: { upsert },
    chatDeviceKey: { findUnique: device },
  };
  const context = {
    database: { client: db, transaction: async (work: (transaction: typeof db) => Promise<unknown>) => work(db) },
    directory: { findUserSummaries: async () => new Map([["peer", { id: "peer" }]]) },
    clock: { now: () => new Date("2026-01-01T00:00:00Z") },
  } as unknown as HandlerContext;
  const start = () => createStartDirectConversationHandler(context)({ senderId: "sender", peerId: "peer" });
  const send = () => createSendMessageHandler(context)({
    senderId: "sender", conversationId: "c1", idempotencyKey: undefined, mentions: undefined,
    message: { kind: "text", encryption: { deviceId: "device", ciphertext: "sealed" }, media: undefined, linkPreview: undefined },
  });
  return { start, send, upsert, device, reachedDevice, conversation };
}

describe("blocked direct conversations", () => {
  it.each([
    { blockerId: "sender", blockedId: "peer" },
    { blockerId: "peer", blockedId: "sender" },
  ])("rejects reopening and sending for $blockerId blocking $blockedId", async (block) => {
    for (const peerLeft of [false, true]) {
      const state = setup([block], peerLeft);
      await expect(state.start()).rejects.toMatchObject({ status: 403, code: "MESSAGE_NOT_ALLOWED" });
      await expect(state.send()).rejects.toMatchObject({ status: 403, code: "MESSAGE_NOT_ALLOWED" });
      expect(state.upsert).not.toHaveBeenCalled();
      expect(state.device).not.toHaveBeenCalled();
    }
  });

  it("rejects a block added after the initial check and before persistence", async () => {
    const blocks: Pair[] = [];
    const state = setup(blocks, false);
    state.device.mockImplementationOnce(async () => {
      blocks.push({ blockerId: "peer", blockedId: "sender" });
      return {};
    });
    await expect(state.send()).rejects.toMatchObject({ status: 403, code: "MESSAGE_NOT_ALLOWED" });
  });

  it("allows an unblocked sender to proceed when the peer has left", async () => {
    const state = setup([], true);
    await expect(state.send()).rejects.toBe(state.reachedDevice);
  });

  it("does not restore a blocked sender who left the conversation", async () => {
    const state = setup([{ blockerId: "peer", blockedId: "sender" }], false);
    state.conversation.members = [{ accountId: "peer", role: "member", leftAt: null }];
    await expect(state.start()).rejects.toMatchObject({ status: 403, code: "MESSAGE_NOT_ALLOWED" });
    expect(state.upsert).not.toHaveBeenCalled();
  });

  it("fails closed when a direct conversation has no identifiable peer", async () => {
    const state = setup([], true);
    state.conversation.directKey = "invalid";
    await expect(state.send()).rejects.toMatchObject({ status: 404, code: "CONVERSATION_NOT_FOUND" });
    expect(state.device).not.toHaveBeenCalled();
  });
});
