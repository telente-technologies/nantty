import { describe, expect, it } from "vitest";

import { createCreateCommentHandler } from "../../src/modules/comments/commands/createComment/createComment.handler.js";
import { createGetPostHandler } from "../../src/modules/posts/queries/getPost/getPost.handler.js";
import { createMemoryStore, type Row } from "../comments/memoryDb.fake.js";
import { authorId, buildPostRow, viewerId } from "./socialPostFakes.fake.js";

const postId = "0192f0a0-0000-7000-8000-0000000000f1";
const otherViewerId = "0192f0a0-0000-7000-8000-00000000c0ff";

function setup(replyPolicy: "everyone" | "following" | "followers" | "mentioned" | "off" = "everyone") {
  return createMemoryStore({ posts: [{ ...buildPostRow({ id: postId, authorId, replyPolicy }) } as Row] });
}

async function setCommentAudience(store: ReturnType<typeof setup>, commentAudience: "everyone" | "following" | "followers" | "mentioned" | "off") {
  const db = store.context.database.client as unknown as { chatSettings: { upsert: (args: unknown) => Promise<unknown> } };
  await db.chatSettings.upsert({ where: { accountId: authorId }, create: { accountId: authorId, commentAudience }, update: { commentAudience } });
}

describe("account-wide comment audience", () => {
  it("applies to existing posts on the server and explains the restriction to viewers", async () => {
    const store = setup();
    await setCommentAudience(store, "off");

    await expect(createCreateCommentHandler(store.context)({ authorId: viewerId, postId, text: "hello", parentCommentId: undefined, mentions: undefined }))
      .rejects.toMatchObject({ status: 403, code: "ACCOUNT_COMMENTS_OFF" });
    expect(store.comments).toHaveLength(0);

    const view = await createGetPostHandler(store.context)({ viewerId, postId });
    expect(view).toMatchObject({ commentAudience: "off", viewerCanReply: false, replyRestriction: { reason: "ACCOUNT_COMMENTS_OFF", message: "This account does not accept comments." } });
  });

  it("does not let an open per-post policy widen the account's followers-only setting", async () => {
    const store = setup("everyone");
    await setCommentAudience(store, "followers");

    await expect(createCreateCommentHandler(store.context)({ authorId: otherViewerId, postId, text: "hello", parentCommentId: undefined, mentions: undefined }))
      .rejects.toMatchObject({ status: 403, code: "ACCOUNT_FOLLOWERS_ONLY" });
    expect(store.comments).toHaveLength(0);

    store.follows.push({ followerId: otherViewerId, followeeId: authorId, state: "accepted" });
    await expect(createCreateCommentHandler(store.context)({ authorId: otherViewerId, postId, text: "hello", parentCommentId: undefined, mentions: undefined })).resolves.toMatchObject({ text: "hello" });
  });

  it("intersects account and per-post restrictions instead of replacing the per-post rule", async () => {
    const store = setup("followers");
    await setCommentAudience(store, "everyone");

    await expect(createCreateCommentHandler(store.context)({ authorId: otherViewerId, postId, text: "hello", parentCommentId: undefined, mentions: undefined }))
      .rejects.toMatchObject({ status: 403, code: "FOLLOWERS_ONLY" });
  });
});
