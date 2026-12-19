import { describe, expect, it, vi } from "vitest";
import { createAddGroupMembersHandler } from "../../src/modules/conversations/commands/addGroupMembers/addGroupMembers.handler.js";
import { createCreateGroupConversationHandler } from "../../src/modules/conversations/commands/createGroupConversation/createGroupConversation.handler.js";
import { createSendMessageHandler } from "../../src/modules/messages/commands/sendMessage/sendMessage.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

type Pair = { blockerId: string; blockedId: string };
type PairFilter = { [Key in keyof Pair]: string | { in: string[] } };
type BlockWhere = PairFilter | { OR: PairFilter[] };
type Kind = "group" | "direct" | "channel" | "business";

function setup(blocks: Pair[] = [], kind: Kind = "group", role = "owner") {
  const reachedWrite = new Error("reached membership write");
  const reachedDevice = new Error("reached device check");
  const reachedMessage = new Error("reached message write");
  const members = ["actor", "existing"].map((accountId) => ({ accountId, role: accountId === "actor" ? role : "member", leftAt: null }));
  const conversation = { id: "c1", kind, members, directKey: "actor:existing" };
  const create = vi.fn(async () => { throw reachedWrite; });
  const upsert = vi.fn(async () => { throw reachedWrite; });
  const device = vi.fn(async (): Promise<object> => { throw reachedDevice; });
  const messageCreate = vi.fn(async () => { throw reachedMessage; });
  const optedOut: string[] = [];
  const db = {
    conversation: { findUnique: vi.fn(async () => conversation), create },
    conversationMember: { upsert },
    chatDeviceKey: { findUnique: device },
    message: { count: vi.fn(async () => 1), create: messageCreate },
    chatSettings: { findMany: vi.fn(async () => optedOut.map((accountId) => ({ accountId }))) },
    block: { count: vi.fn(async ({ where }: { where: BlockWhere }) => {
      const filters = "OR" in where ? where.OR : [where];
      return blocks.filter((pair) => filters.some((filter) =>
        (typeof filter.blockerId === "string" ? filter.blockerId === pair.blockerId : filter.blockerId.in.includes(pair.blockerId))
        && (typeof filter.blockedId === "string" ? filter.blockedId === pair.blockedId : filter.blockedId.in.includes(pair.blockedId)),
      )).length;
    }) },
  };
  const context = {
    database: { client: db, transaction: async (work: (transaction: typeof db) => Promise<unknown>) => work(db) },
    directory: { findUserSummaries: async (ids: string[]) => new Map(ids.map((id) => [id, { id }])) },
    clock: { now: () => new Date("2026-01-01T00:00:00Z") },
  } as unknown as HandlerContext;
  const createGroup = (memberIds: string[]) => createCreateGroupConversationHandler(context)({ creatorId: "actor", plaintextName: undefined, encryptedAttributes: "A".repeat(64), photoMediaId: undefined, memberIds });
  const add = (userIds: string[]) => createAddGroupMembersHandler(context)({ actorId: "actor", conversationId: "c1", userIds });
  const send = (messageKind: "text" | "control" = "text") => createSendMessageHandler(context)({
    senderId: "actor", conversationId: "c1", idempotencyKey: undefined, mentions: undefined,
    message: { kind: messageKind, encryption: { deviceId: "device", ciphertext: "sealed" }, media: undefined, linkPreview: undefined },
  });
  return { db, members, conversation, optedOut, createGroup, add, send, reachedWrite, reachedDevice, reachedMessage };
}

describe("group block policy", () => {
  it.each([
    ["actor", "new"], ["new", "actor"], ["new", "other"], ["other", "new"],
  ])("rejects group creation for %s blocking %s without creating any members", async (blockerId, blockedId) => {
    const state = setup([{ blockerId, blockedId }]);
    await expect(state.createGroup(["new", "other"])).rejects.toMatchObject({ status: 403, code: "GROUP_MEMBERS_BLOCKED" });
    expect(state.db.conversation.create).not.toHaveBeenCalled();
  });

  it.each([
    ["actor", "new"], ["new", "actor"], ["existing", "new"], ["new", "existing"], ["new", "other"], ["other", "new"],
  ])("rejects adding members for %s blocking %s without partial membership", async (blockerId, blockedId) => {
    const state = setup([{ blockerId, blockedId }]);
    await expect(state.add(["new", "other"])).rejects.toMatchObject({ status: 403, code: "GROUP_MEMBERS_BLOCKED" });
    expect(state.db.conversationMember.upsert).not.toHaveBeenCalled();
  });

  it("allows unblocked group creation and member addition to reach their writes", async () => {
    const state = setup();
    await expect(state.createGroup(["new", "other"])).rejects.toBe(state.reachedWrite);
    await expect(state.add(["new"])).rejects.toBe(state.reachedWrite);
    expect(state.db.conversation.create).toHaveBeenCalledTimes(1);
    expect(state.db.conversationMember.upsert).toHaveBeenCalledTimes(1);
  });

  it("does not prevent adding an unrelated member because existing members blocked each other", async () => {
    const state = setup([{ blockerId: "actor", blockedId: "existing" }]);
    await expect(state.add(["new"])).rejects.toBe(state.reachedWrite);
    expect(state.db.conversationMember.upsert).toHaveBeenCalledTimes(1);
  });

  it("enforces direct-add opt out even when no blocks exist", async () => {
    const state = setup();
    state.optedOut.push("new");
    await expect(state.createGroup(["new"])).rejects.toMatchObject({ status: 409, code: "GROUP_INVITATION_REQUIRED" });
    await expect(state.add(["new"])).rejects.toMatchObject({ status: 409, code: "GROUP_INVITATION_REQUIRED" });
    expect(state.db.conversation.create).not.toHaveBeenCalled();
    expect(state.db.conversationMember.upsert).not.toHaveBeenCalled();
  });

  it.each(["channel", "business", "direct"] as const)("does not admit members to %s through the group endpoint", async (kind) => {
    const state = setup([], kind);
    await expect(state.add(["new"])).rejects.toMatchObject({ status: 403, code: "NOT_A_GROUP" });
    expect(state.db.conversationMember.upsert).not.toHaveBeenCalled();
  });

  it("requires an active group admin for membership changes", async () => {
    const state = setup([], "group", "member");
    await expect(state.add(["new"])).rejects.toMatchObject({ status: 403, code: "NOT_GROUP_ADMIN" });
    state.members.shift();
    await expect(state.add(["new"])).rejects.toMatchObject({ status: 404, code: "CONVERSATION_NOT_FOUND" });
    expect(state.db.conversationMember.upsert).not.toHaveBeenCalled();
  });

  it.each([["actor", "existing"], ["existing", "actor"], ["actor", "third"], ["third", "actor"]])(
    "denies an encrypted group send when the sender is involved in %s blocking %s", async (blockerId, blockedId) => {
      const state = setup([{ blockerId, blockedId }]);
      state.members.push({ accountId: "third", role: "member", leftAt: null });
      for (const kind of ["text", "control"] as const) await expect(state.send(kind)).rejects.toMatchObject({ status: 403, code: "MESSAGE_NOT_ALLOWED" });
      expect(state.db.chatDeviceKey.findUnique).not.toHaveBeenCalled();
    },
  );

  it.each([["existing", "third"], ["third", "existing"]])(
    "does not freeze an unrelated sender when %s blocks %s", async (blockerId, blockedId) => {
      const state = setup([{ blockerId, blockedId }]);
      state.members.push({ accountId: "third", role: "member", leftAt: null });
      state.db.chatDeviceKey.findUnique.mockResolvedValue({});
      await expect(state.send()).rejects.toBe(state.reachedMessage);
      expect(state.db.block.count).toHaveBeenCalledTimes(2);
      expect(state.db.message.create).toHaveBeenCalledTimes(1);
    },
  );

  it("lets unblocked groups and non-group conversations proceed normally", async () => {
    for (const kind of ["group", "channel", "business"] as const) {
      const state = setup([{ blockerId: "actor", blockedId: "existing" }], kind);
      if (kind === "group") state.db.block.count.mockResolvedValue(0);
      await expect(state.send()).rejects.toBe(state.reachedDevice);
      if (kind !== "group") expect(state.db.block.count).not.toHaveBeenCalled();
    }
  });

  it("checks refreshed membership before adding", async () => {
    const state = setup([{ blockerId: "late", blockedId: "new" }]);
    state.db.conversation.findUnique.mockImplementationOnce(async () => ({ ...state.conversation, members: [...state.members] }));
    state.db.conversation.findUnique.mockImplementationOnce(async () => ({ ...state.conversation, members: [...state.members, { accountId: "late", role: "member", leftAt: null }] }));
    await expect(state.add(["new"])).rejects.toMatchObject({ status: 403, code: "GROUP_MEMBERS_BLOCKED" });
    expect(state.db.conversationMember.upsert).not.toHaveBeenCalled();
  });

  it("rechecks authorization at the membership write", async () => {
    const state = setup();
    state.db.conversation.findUnique.mockImplementationOnce(async () => ({ ...state.conversation, members: [...state.members] }));
    state.db.conversation.findUnique.mockImplementationOnce(async () => ({ ...state.conversation, members: state.members.filter((member) => member.accountId !== "actor") }));
    await expect(state.add(["new"])).rejects.toMatchObject({ status: 404, code: "CONVERSATION_NOT_FOUND" });
    expect(state.db.conversationMember.upsert).not.toHaveBeenCalled();
  });

  it("rechecks group blocks in the message transaction before any write", async () => {
    const state = setup();
    state.db.chatDeviceKey.findUnique.mockResolvedValue({});
    state.db.block.count.mockResolvedValueOnce(0).mockResolvedValueOnce(1);
    await expect(state.send()).rejects.toMatchObject({ status: 403, code: "MESSAGE_NOT_ALLOWED" });
    expect(state.db.message.create).not.toHaveBeenCalled();
  });

  it("lets an unblocked encrypted group message reach its write", async () => {
    const state = setup();
    state.db.chatDeviceKey.findUnique.mockResolvedValue({});
    await expect(state.send()).rejects.toBe(state.reachedMessage);
    expect(state.db.block.count).toHaveBeenCalledTimes(2);
  });
});
