CREATE TABLE "topic_preferences" (
  "userId" UUID NOT NULL,
  "topic" VARCHAR(64) NOT NULL,
  "sentiment" VARCHAR(16) NOT NULL,
  "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "topic_preferences_pkey" PRIMARY KEY ("userId", "topic"),
  CONSTRAINT "topic_preferences_sentiment_check" CHECK ("sentiment" IN ('interested', 'notInterested', 'dismissed', 'prompted'))
);
CREATE INDEX "topic_preferences_userId_updatedAt_idx" ON "topic_preferences"("userId", "updatedAt");
