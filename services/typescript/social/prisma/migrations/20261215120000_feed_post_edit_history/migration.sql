ALTER TABLE "posts" ADD COLUMN "contentEditedAt" TIMESTAMP(3);

CREATE TABLE "post_edit_history" (
  "id" UUID NOT NULL,
  "postId" UUID NOT NULL,
  "authorId" UUID NOT NULL,
  "text" TEXT NOT NULL,
  "editedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "expiresAt" TIMESTAMP(3) NOT NULL,
  CONSTRAINT "post_edit_history_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "post_edit_history_postId_fkey" FOREIGN KEY ("postId") REFERENCES "posts"("id") ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX "post_edit_history_postId_editedAt_idx" ON "post_edit_history"("postId", "editedAt");
CREATE INDEX "post_edit_history_expiresAt_idx" ON "post_edit_history"("expiresAt");
