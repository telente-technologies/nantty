CREATE TABLE "journal_line_account_order" (
  "line_id" uuid NOT NULL,
  "account_id" uuid NOT NULL,
  "account_version" bigint NOT NULL,
  "line_number" bigint NOT NULL,
  PRIMARY KEY ("line_id"),
  CONSTRAINT "journal_line_account_order_lines" FOREIGN KEY ("line_id") REFERENCES "journal_lines" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "journal_line_account_order_accounts" FOREIGN KEY ("account_id") REFERENCES "ledger_accounts" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "journal_line_account_order_sequence_positive" CHECK ("account_version" > 0),
  CONSTRAINT "journal_line_account_order_line_non_negative" CHECK ("line_number" >= 0),
  CONSTRAINT "journal_line_account_order_account_version_line" UNIQUE ("account_id", "account_version", "line_number")
);

INSERT INTO "journal_line_account_order" ("line_id", "account_id", "account_version", "line_number")
SELECT lines."id", lines."account_id",
       dense_rank() OVER (PARTITION BY lines."account_id" ORDER BY entries."posted_at", entries."id"),
       lines."line_number"
FROM "journal_lines" AS lines
JOIN "journal_entries" AS entries ON entries."id" = lines."entry_id";

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM (
      SELECT lines."balance_after_minor",
             lag(lines."balance_after_minor", 1, 0) OVER (
               PARTITION BY lines."account_id" ORDER BY account_order."account_version", account_order."line_number"
             ) AS previous_balance,
             lines."amount_minor",
             CASE WHEN lines."direction"::text = accounts."normal_side"::text
                  THEN lines."amount_minor" ELSE -lines."amount_minor" END AS signed_change
      FROM "journal_line_account_order" AS account_order
      JOIN "journal_lines" AS lines ON lines."id" = account_order."line_id"
      JOIN "ledger_accounts" AS accounts ON accounts."id" = account_order."account_id"
    ) AS ordered_history
    WHERE ordered_history."balance_after_minor" <> ordered_history."previous_balance" + ordered_history."signed_change"
  ) THEN
    RAISE EXCEPTION 'journal account history cannot be safely ordered from posted_at; reconcile ledger history before applying account-order migration';
  END IF;
END $$;

UPDATE "ledger_accounts" AS accounts
SET "version" = GREATEST(accounts."version", account_order."last_version")
FROM (
  SELECT "account_id", MAX("account_version") AS "last_version"
  FROM "journal_line_account_order"
  GROUP BY "account_id"
) AS account_order
WHERE accounts."id" = account_order."account_id";

CREATE FUNCTION capture_journal_line_account_order() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $$
DECLARE
  account_version bigint;
BEGIN
  EXECUTE format('SELECT version FROM %I.ledger_accounts WHERE id = $1', TG_TABLE_SCHEMA)
    INTO account_version USING NEW.account_id;
  IF account_version IS NULL OR account_version < 1 THEN
    RAISE EXCEPTION 'journal line account has no persisted posting version' USING ERRCODE = '23514';
  END IF;
  EXECUTE format('INSERT INTO %I.journal_line_account_order (line_id, account_id, account_version, line_number) VALUES ($1, $2, $3, $4)', TG_TABLE_SCHEMA)
    USING NEW.id, NEW.account_id, account_version, NEW.line_number;
  RETURN NEW;
END $$;

CREATE TRIGGER journal_lines_capture_account_order AFTER INSERT ON "journal_lines"
FOR EACH ROW EXECUTE FUNCTION capture_journal_line_account_order();
CREATE TRIGGER journal_line_account_order_append_only BEFORE UPDATE OR DELETE ON "journal_line_account_order"
FOR EACH ROW EXECUTE FUNCTION refuse_change_to_append_only_history();
CREATE TRIGGER journal_line_account_order_no_truncate BEFORE TRUNCATE ON "journal_line_account_order"
FOR EACH STATEMENT EXECUTE FUNCTION refuse_change_to_append_only_history();

GRANT SELECT ON "journal_line_account_order" TO nantty_readers;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON "journal_line_account_order" FROM CURRENT_USER;
