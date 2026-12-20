export interface EditFeedPostCommand {
  readonly actorId: string;
  readonly postId: string;
  readonly text: string;
}
