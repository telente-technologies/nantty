CREATE TABLE "muted_accounts" (
  "muterId" UUID NOT NULL,
  "mutedId" UUID NOT NULL,
  "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "muted_accounts_pkey" PRIMARY KEY ("muterId", "mutedId"),
  CONSTRAINT "muted_accounts_no_self_mute" CHECK ("muterId" <> "mutedId")
);
CREATE INDEX "muted_accounts_mutedId_idx" ON "muted_accounts"("mutedId");

CREATE TABLE "account_lists" (
  "id" UUID NOT NULL,
  "ownerId" UUID NOT NULL,
  "name" VARCHAR(48) NOT NULL,
  "nameKey" VARCHAR(48) NOT NULL,
  "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updatedAt" TIMESTAMP(3) NOT NULL,
  CONSTRAINT "account_lists_pkey" PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "account_lists_ownerId_nameKey_key" ON "account_lists"("ownerId", "nameKey");
CREATE INDEX "account_lists_ownerId_createdAt_idx" ON "account_lists"("ownerId", "createdAt");

CREATE TABLE "account_list_members" (
  "listId" UUID NOT NULL,
  "accountId" UUID NOT NULL,
  "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT "account_list_members_pkey" PRIMARY KEY ("listId", "accountId"),
  CONSTRAINT "account_list_members_listId_fkey" FOREIGN KEY ("listId") REFERENCES "account_lists"("id") ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE INDEX "account_list_members_accountId_idx" ON "account_list_members"("accountId");
