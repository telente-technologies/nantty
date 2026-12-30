CREATE TABLE "provider_money_legs" (
	"id" uuid NOT NULL,
	"created_at" timestamptz NOT NULL,
	"operation_type" character varying NOT NULL,
	"operation_reference" character varying NOT NULL,
	"provider" character varying NOT NULL,
	"leg" character varying NOT NULL,
	"idempotency_key" character varying NOT NULL,
	"source_ref" character varying NOT NULL DEFAULT '',
	"destination_ref" character varying NOT NULL DEFAULT '',
	"amount_minor" bigint NOT NULL,
	"fee_minor" bigint NOT NULL DEFAULT 0,
	"currency" character varying NOT NULL,
	"status" character varying NOT NULL DEFAULT 'intent',
	"provider_id" character varying NOT NULL DEFAULT '',
	"outcome" character varying NOT NULL DEFAULT '',
	"failure_reason" character varying NOT NULL DEFAULT '',
	"reconciliation_reason" character varying NOT NULL DEFAULT '',
	"attempts" bigint NOT NULL DEFAULT 0,
	"claimed_at" timestamptz NULL,
	"submitted_at" timestamptz NULL,
	"finished_at" timestamptz NULL,
	"updated_at" timestamptz NOT NULL,
	PRIMARY KEY ("id"),
	CONSTRAINT "provider_money_legs_amount_positive" CHECK (amount_minor > 0),
	CONSTRAINT "provider_money_legs_fee_not_negative" CHECK (fee_minor >= 0)
);
CREATE UNIQUE INDEX "providermoneyleg_operation_type_operation_reference_leg" ON "provider_money_legs" ("operation_type", "operation_reference", "leg");
CREATE UNIQUE INDEX "providermoneyleg_idempotency_key" ON "provider_money_legs" ("idempotency_key");
CREATE INDEX "providermoneyleg_status_updated_at" ON "provider_money_legs" ("status", "updated_at");
