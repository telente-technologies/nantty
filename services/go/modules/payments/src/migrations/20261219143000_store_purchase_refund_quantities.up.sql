CREATE TABLE "store_purchase_refund_states" (
    "store_purchase_id" uuid NOT NULL,
    "purchase_quantity" bigint NOT NULL,
    "refunded_quantity" bigint NOT NULL DEFAULT 0,
    "updated_at" timestamptz NOT NULL,
    PRIMARY KEY ("store_purchase_id"),
    CONSTRAINT "store_purchase_refund_states_purchase_quantity_positive" CHECK ("purchase_quantity" > 0),
    CONSTRAINT "store_purchase_refund_states_refunded_quantity_range" CHECK ("refunded_quantity" >= 0 AND "refunded_quantity" <= "purchase_quantity"),
    CONSTRAINT "store_purchase_refund_states_purchase_fkey" FOREIGN KEY ("store_purchase_id") REFERENCES "store_purchases" ("id") ON DELETE CASCADE
);

INSERT INTO "store_purchase_refund_states" ("store_purchase_id", "purchase_quantity", "refunded_quantity", "updated_at")
SELECT "id", 1, 0, "created_at" FROM "store_purchases";
