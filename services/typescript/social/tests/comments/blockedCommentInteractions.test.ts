import { describe, expect, it } from "vitest";

import { createCreateCommentHandler } from "../../src/modules/comments/commands/createComment/createComment.handler.js";
import { createLikeCommentHandler } from "../../src/modules/comments/commands/likeComment/likeComment.handler.js";
import { createGetCommentHandler } from "../../src/modules/comments/queries/getComment/getComment.handler.js";
import { authorId, buildPostRow, viewerId } from "../posts/socialPostFakes.fake.js";
import { createMemoryStore, type Row } from "./memoryDb.fake.js";
import { buildComment } from "./pinStore.fake.js";

const postId = "0192f0a0-0000-7000-8000-0000000000a1";
const commentId = "0192f0a0-0000-7000-8000-0000000000d1";
const commenter = "0192f0a0-0000-7000-8000-00000000c001";

describe("blocked comment interactions", () => {
  it.each([
    { blockerId: viewerId, blockedId: commenter },
    { blockerId: commenter, blockedId: viewerId },
  ])("rejects direct reads, likes and replies for $blockerId blocking $blockedId", async (block) => {
    const store = createMemoryStore({
      posts: [buildPostRow({ id: postId, authorId }) as unknown as Row],
      comments: [buildComment({ id: commentId, postId, authorId: commenter })],
    });
    store.blocks.push(block);

    await expect(createGetCommentHandler(store.context)({ viewerId, commentId })).rejects.toMatchObject({ status: 404, code: "COMMENT_NOT_FOUND" });
    await expect(createLikeCommentHandler(store.context)({ actorId: viewerId, commentId })).rejects.toMatchObject({ status: 404, code: "COMMENT_NOT_FOUND" });
    await expect(createCreateCommentHandler(store.context)({ authorId: viewerId, postId, text: "reply", parentCommentId: commentId, mentions: undefined }))
      .rejects.toMatchObject({ status: 404, code: "COMMENT_NOT_FOUND" });
    expect(store.comments).toHaveLength(1);
    expect(store.events).toHaveLength(0);
  });
});
