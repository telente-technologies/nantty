import { shownToViewers } from "../../../constants/moderation.constant.js";
import type { Prisma } from "../../../generated/prisma/client.js";

export const visibleTo = (viewerId?: string): Prisma.CommentWhereInput => ({
  ...shownToViewers,
  AND: [viewerId === undefined ? { hiddenAt: null } : { OR: [{ hiddenAt: null }, { authorId: viewerId }] }],
});
