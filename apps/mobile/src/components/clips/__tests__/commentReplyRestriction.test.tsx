import { act, renderHook } from "@testing-library/react-native";

import { useCommentThreadController } from "../commentThreadController.hook";
import { postCommentsService } from "@/services/content/postComments.service";
import type { Comment } from "@/types";

jest.mock("@/services/content/postComments.service", () => ({ postCommentsService: { addCommentToPost: jest.fn() } }));
jest.mock("@/store/auth.store", () => ({
  useAuthStore: (selector: (state: { user: { id: string } }) => unknown) => selector({ user: { id: "author" } }),
}));
jest.mock("@/utils/requireAuth.util", () => ({
  requireAuthThen: (action: () => void) => action(),
  requireAuthAfterClosingModal: (_close: () => void, action: () => void) => action(),
}));

const comment = { id: "c1", postId: "p1", author: { id: "other", username: "other" } } as Comment;

it("blocks text and video replies when a clip becomes restricted", async () => {
  const startVideo = jest.fn();
  const { result, rerender } = await renderHook(
    ({ canReply }: { canReply: boolean }) => useCommentThreadController("p1", undefined, { clipAuthorId: "author", onStartVideoReply: startVideo }, "author", canReply),
    { initialProps: { canReply: true } },
  );
  expect(result.current.canReplyWithVideoTo(comment)).toBe(true);
  await rerender({ canReply: false });
  expect(result.current.canReplyWithVideoTo(comment)).toBe(false);
  await act(() => {
    result.current.startReplyingToComment(comment);
    result.current.startVideoReplyTo(comment);
    result.current.submitCommentOrReplyText("hello");
  });
  expect(result.current.replyTarget).toBeNull();
  expect(startVideo).not.toHaveBeenCalled();
  expect(postCommentsService.addCommentToPost).not.toHaveBeenCalled();
});
