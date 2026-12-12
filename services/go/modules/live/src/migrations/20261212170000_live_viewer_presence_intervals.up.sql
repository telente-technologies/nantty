CREATE TABLE "live_viewer_presence_intervals" (
  "id" uuid NOT NULL,
  "live_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "joined_at" timestamptz NOT NULL,
  "left_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
CREATE INDEX "live_viewer_presence_intervals_live_id_user_id" ON "live_viewer_presence_intervals" ("live_id", "user_id");
CREATE UNIQUE INDEX "live_viewer_presence_intervals_open" ON "live_viewer_presence_intervals" ("live_id", "user_id") WHERE "left_at" IS NULL;
