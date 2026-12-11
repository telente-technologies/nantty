ALTER TABLE "chat_settings"
  ADD COLUMN "commentAudience" "ReplyPolicy" NOT NULL DEFAULT 'everyone';
