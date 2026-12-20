DROP TRIGGER "journal_line_account_order_no_truncate" ON "journal_line_account_order";
DROP TRIGGER "journal_line_account_order_append_only" ON "journal_line_account_order";
DROP TRIGGER "journal_lines_capture_account_order" ON "journal_lines";
DROP FUNCTION capture_journal_line_account_order();
DROP TABLE "journal_line_account_order";
