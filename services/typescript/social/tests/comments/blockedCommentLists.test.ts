import { describe, expect, it } from "vitest";

import { createGetCommentHandler } from "../../src/modules/comments/queries/getComment/getComment.handler.js";
import { createGetCommentThreadHandler } from "../../src/modules/comments/queries/getCommentThread/getCommentThread.handler.js";
import { createGetPostConversationHandler } from "../../src/modules/comments/queries/getPostConversation/getPostConversation.handler.js";
import { createListCommentRepliesHandler } from "../../src/modules/comments/queries/listCommentReplies/listCommentReplies.handler.js";
import { createListPostCommentsHandler } from "../../src/modules/comments/queries/listPostComments/listPostComments.handler.js";
import { createListMyPostCommentsHandler } from "../../src/modules/comments/queries/listMyPostComments/listMyPostComments.handler.js";
import { commentRankingRepository } from "../../src/modules/comments/repositories/commentRanking.repository.js";
import { authorId, buildPostRow, viewerId } from "../posts/socialPostFakes.fake.js";
import { createMemoryStore, type Row } from "./memoryDb.fake.js";
import { buildComment } from "./pinStore.fake.js";

const postId = "0192f0a0-0000-7000-8000-0000000000a1";
const rootId = "0192f0a0-0000-7000-8000-000000000001";
const id = (n: number) => `0192f0a0-0000-7000-8000-${String(n).padStart(12, "0")}`;
const blocked = "0192f0a0-0000-7000-8000-00000000c001";
const other = "0192f0a0-0000-7000-8000-00000000c002";

function setup(reverse: boolean) {
  const store = createMemoryStore({
    posts: [buildPostRow({ id: postId, authorId }) as unknown as Row],
    comments: [
      buildComment({ id: rootId, postId, authorId: other, replyCount: 3 }),
      buildComment({ id: id(2), postId, authorId: blocked, parentCommentId: rootId, rootCommentId: rootId, path: rootId, depth: 1, replyCount: 1 }),
      buildComment({ id: id(3), postId, authorId: other, parentCommentId: id(2), rootCommentId: rootId, path: `${rootId}/${id(2)}`, depth: 2 }),
      buildComment({ id: id(4), postId, authorId: other, parentCommentId: rootId, rootCommentId: rootId, path: rootId, depth: 1 }),
      buildComment({ id: id(5), postId, authorId: other, parentCommentId: rootId, rootCommentId: rootId, path: rootId, depth: 1 }),
      buildComment({ id: id(6), postId, authorId: blocked }),
    ],
  });
  store.blocks.push(reverse ? { blockerId: blocked, blockedId: viewerId } : { blockerId: viewerId, blockedId: blocked });
  const db = store.context.database.client as unknown as { comment: { findMany: (args: Record<string, unknown>) => Promise<Row[]> } };
  const findMany = db.comment.findMany;
  db.comment.findMany = async (args) => {
    const { take, skip, cursor, ...rest } = args;
    const rows = await findMany(rest);
    const remaining = cursor === undefined ? rows.slice(Number(skip ?? 0)) : rows.filter((row) => String(row["id"]) > (cursor as { id: string }).id);
    return remaining.slice(0, take === undefined ? undefined : Number(take));
  };
  return store;
}

describe("blocked comments in lists and threads", () => {
  it.each([false, true])("hides blocked roots and descendants in both directions (%s)", async (reverse) => {
    const store = setup(reverse);
    const list = await createListPostCommentsHandler(store.context)({ viewerId, postId, cursor: undefined, limit: 10 });
    expect(list.data.map((item) => item.id)).not.toContain(id(6));
    const root = list.data.find((item) => item.id === rootId);
    expect(root?.type === "comment" && root.replyCount).toBe(2);
    for (const sort of ["relevant", "latest", "likes"] as const) {
      const page = await createGetPostConversationHandler(store.context)({ viewerId, postId, sort, filter: undefined, cursor: undefined, limit: 10 });
      expect(JSON.stringify(page.data)).not.toContain(blocked);
      expect(JSON.stringify(page.data)).not.toContain(id(3));
    }
    await expect(createGetCommentHandler(store.context)({ viewerId, commentId: id(3) })).rejects.toMatchObject({ status: 404 });
    const thread = await createGetCommentThreadHandler(store.context)({ viewerId, commentId: rootId, cursor: undefined, limit: 10 });
    expect(thread.focus.replyCount).toBe(2);
    expect(thread.data.map((item) => item.id)).toEqual([id(4), id(5)]);
    expect(JSON.stringify(thread.data)).not.toContain(blocked);
  });

  it("hides muted comments and their descendants on direct reads", async () => {
    const store = setup(false);
    store.blocks.length = 0;
    store.mutedAccounts.push({ muterId: viewerId, mutedId: blocked });
    const get = createGetCommentHandler(store.context);
    await expect(get({ viewerId, commentId: id(6) })).rejects.toMatchObject({ status: 404 });
    await expect(get({ viewerId, commentId: id(3) })).rejects.toMatchObject({ status: 404 });
    await expect(createListCommentRepliesHandler(store.context)({
      viewerId, commentId: id(2), cursor: undefined, limit: 10,
    })).rejects.toMatchObject({ status: 404 });
    await expect(get({ viewerId, commentId: id(4) })).resolves.toMatchObject({ id: id(4) });
  });

  it("fills pages after blocked rows without gaps or duplicates", async () => {
    const store = setup(false);
    const list = createListCommentRepliesHandler(store.context);
    const first = await list({ viewerId, commentId: rootId, cursor: undefined, limit: 1 });
    expect(first.data.map((row) => row.id)).toEqual([id(4)]);
    expect(first.nextCursor).toBe(id(4));
    const second = await list({ viewerId, commentId: rootId, cursor: first.nextCursor ?? undefined, limit: 1 });
    expect(second.data.map((row) => row.id)).toEqual([id(5)]);
    expect(second.nextCursor).toBeNull();
  });

  it("does not rank roots using replies or authors hidden by mute controls", async () => {
    const rootWithHiddenReplies = id(20);
    const rootWithVisibleReply = id(21);
    const hiddenAuthor = "0192f0a0-0000-7000-8000-00000000c003";
    const store = createMemoryStore({
      posts: [buildPostRow({ id: postId, authorId }) as unknown as Row],
      comments: [
        buildComment({ id: rootWithHiddenReplies, postId, authorId: other, replyCount: 20 }),
        buildComment({ id: rootWithVisibleReply, postId, authorId: other, replyCount: 1 }),
        buildComment({ id: id(22), postId, authorId: hiddenAuthor, parentCommentId: rootWithHiddenReplies, rootCommentId: rootWithHiddenReplies, path: rootWithHiddenReplies, depth: 1 }),
        buildComment({ id: id(23), postId, authorId: "visible-replier", parentCommentId: rootWithVisibleReply, rootCommentId: rootWithVisibleReply, path: rootWithVisibleReply, depth: 1 }),
        buildComment({ id: id(24), postId, authorId: hiddenAuthor }),
      ],
    });
    store.mutedAccounts.push({ muterId: viewerId, mutedId: hiddenAuthor });

    const page = await createGetPostConversationHandler(store.context)({ viewerId, postId, sort: "relevant", filter: undefined, cursor: undefined, limit: 10 });
    expect(page.data.filter((item) => item.type === "comment").map((item) => item.id)).toEqual([rootWithVisibleReply, rootWithHiddenReplies]);
  });

  it("invalidates cached rankings for affected viewers after block or mute changes", async () => {
    const store = createMemoryStore();
    store.snapshots.push({ id: "viewer-snapshot", viewerId, commentIds: [] }, { id: "other-snapshot", viewerId: "other-viewer", commentIds: [] });
    await commentRankingRepository.invalidateViewerSnapshots(store.context.database.client, [viewerId]);
    expect(store.snapshots.map((snapshot) => snapshot["id"])).toEqual(["other-snapshot"]);
  });

  it("refills a ranked snapshot when an author is blocked between pages", async () => {
    const store = setup(false);
    store.blocks.length = 0;
    store.comments.push(buildComment({ id: id(7), postId, authorId: "another" }), buildComment({ id: id(8), postId, authorId: "third" }));
    const list = createListPostCommentsHandler(store.context);
    const first = await list({ viewerId, postId, cursor: undefined, limit: 1 });
    const keys = store.snapshots[0]?.["commentIds"] as string[];
    const secondAuthor = store.comments.find((row) => row["id"] === keys[1])?.["authorId"];
    store.blocks.push({ blockerId: viewerId, blockedId: secondAuthor });
    const next = await list({ viewerId, postId, cursor: first.nextCursor ?? undefined, limit: 2 });
    expect(next.data).toHaveLength(2);
    expect(next.data.map((item) => item.id)).not.toContain(keys[1]);
  });

  it("continues after the previous reply's author becomes blocked", async () => {
    const store = setup(false);
    store.blocks.length = 0;
    const list = createListCommentRepliesHandler(store.context);
    const first = await list({ viewerId, commentId: rootId, cursor: undefined, limit: 1 });
    expect(first.data.map((row) => row.id)).toEqual([id(2)]);
    store.blocks.push({ blockerId: blocked, blockedId: viewerId });
    const next = await list({ viewerId, commentId: rootId, cursor: first.nextCursor ?? undefined, limit: 1 });
    expect(next.data.map((row) => row.id)).toEqual([id(4)]);
  });

  it("omits blocked authors from the post owner's inbox and previews", async () => {
    const store = setup(false);
    store.blocks.length = 0;
    store.blocks.push({ blockerId: blocked, blockedId: authorId });
    const list = await createListMyPostCommentsHandler(store.context)({ ownerId: authorId, filter: "all", postId: undefined, search: undefined, cursor: undefined, limit: 10 });
    expect(JSON.stringify(list.data)).not.toContain(blocked);
    const child = store.comments.find((row) => row["id"] === id(3)) as Row;
    child["hiddenAt"] = store.now;
    const hidden = await createListMyPostCommentsHandler(store.context)({ ownerId: authorId, filter: "hidden", postId: undefined, search: undefined, cursor: undefined, limit: 10 });
    expect(hidden.data).toHaveLength(0);
  });
});
