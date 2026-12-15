import { describe, expect, it, vi } from "vitest";
import { createSendMessageHandler } from "../../src/modules/messages/commands/sendMessage/sendMessage.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

describe("group message mentions", () => {
  it("uses refreshed members and sender role for stored mentions and notification events", async () => {
    const now = new Date("2026-01-01T00:00:00Z");
    const member = (accountId: string, role: string) => ({ accountId, role, leftAt: null, inboxFolder: "chats", mutedAlways: false, mutedUntil: null });
    const initial = {
      id: "c1", kind: "group", disappearingMessagesSeconds: null, onlyAdminsCanMentionAll: true,
      members: [member("actor", "admin"), member("departed", "member"), member("kept", "member")],
    };
    const current = { ...initial, members: [member("actor", "member"), member("kept", "member")] };
    const findConversation = vi.fn().mockResolvedValueOnce(initial).mockResolvedValueOnce(current);
    const outbox = vi.fn(async (_args: { data: unknown }) => ({ count: 1 }));
    const createMessage = vi.fn(async ({ data }: { data: Record<string, unknown> }) => ({
      ...data, id: "m1", mediaId: null, mediaType: null, mediaPurgedAt: null, hiddenAt: null,
      mediaExpiresAt: null, linkPreviewEnvelope: null, clientMessageId: null,
    }));
    const db = {
      conversation: { findUnique: findConversation, update: vi.fn(async () => ({})) },
      conversationMember: { updateMany: vi.fn(async () => ({ count: 1 })) },
      block: { count: vi.fn(async () => 0), findMany: vi.fn(async () => []) },
      follow: { findUnique: vi.fn(async () => null) },
      chatDeviceKey: { findUnique: vi.fn(async () => ({})) },
      chatSettings: { findMany: vi.fn(async () => []) },
      message: { count: vi.fn(async () => 1), create: createMessage, findUnique: vi.fn(async () => createMessage.mock.results[0]?.value) },
      outboxEvent: { createMany: outbox },
    };
    const context = {
      database: { client: db, transaction: async (work: (transaction: typeof db) => Promise<unknown>) => work(db) },
      directory: {
        findUserSummaries: async (ids: string[]) => new Map(ids.map((id) => [id, { id, username: id, name: id }])),
        findMentionTargetStatuses: async (ids: string[]) => new Map(ids.map((id) => [id, { status: "active" }])),
        findMentionPrivacy: async () => new Map(),
      },
      clock: { now: () => now },
    } as unknown as HandlerContext;
    const result = await createSendMessageHandler(context)({
      senderId: "actor", conversationId: "c1", idempotencyKey: undefined,
      message: { kind: "text", encryption: { deviceId: "device", ciphertext: "sealed" }, media: undefined, linkPreview: undefined },
      mentions: [
        { userId: "departed", username: "departed", start: 0, length: 9 },
        { userId: "kept", username: "kept", start: 10, length: 5 },
        { type: "all", start: 16, length: 4 },
      ],
    });
    const kept = [{ userId: "kept", username: "kept", start: 10, length: 5 }];
    expect(createMessage.mock.calls[0]?.[0].data.mentions).toEqual(kept);
    expect(result.mentions).toEqual(kept);
    const events = outbox.mock.calls[0]?.[0].data as { eventType: string; payload: { data: Record<string, unknown> } }[];
    expect(events.filter((event) => event.eventType === "mention.created").map((event) => event.payload.data.recipientUserId)).toEqual(["kept"]);
    expect(events.find((event) => event.eventType === "message.created")?.payload.data).toMatchObject({ recipientIds: ["kept"], message: { mentions: kept } });
  });
});
