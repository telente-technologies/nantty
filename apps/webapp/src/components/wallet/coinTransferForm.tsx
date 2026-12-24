"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { PeoplePicker, togglePerson } from "@/components/messages/peoplePicker";
import { useSession } from "@/components/providers/sessionProvider";
import { Button } from "@/components/ui/button";
import { createIdempotencyKey, readErrorMessageForDisplay } from "@/services/clientApi.service";
import { coinsService } from "@/services/webActions.service";
import { removeMatchingTransferIntent } from "@/utils/coinTransferIntent.util";
import type { UserSummary } from "@/types";

import styles from "./coinTransferForm.module.css";

const balanceKey = ["coins", "balance"] as const;
const activityKey = ["coins", "activity"] as const;
const pendingTransferStoragePrefix = "nantty.pending-web-coin-transfer.v1";

interface PendingTransferIntent {
  readonly accountId: string;
  readonly idempotencyKey: string;
  readonly recipientId: string;
  readonly recipientUsername: string;
  readonly coins: number;
  readonly feeBasisPoints: number;
}

function pendingIntentKey(accountId: string): string {
  return `${pendingTransferStoragePrefix}.${encodeURIComponent(accountId)}`;
}

function readPendingIntent(accountId: string): PendingTransferIntent | null {
  const raw = window.localStorage.getItem(pendingIntentKey(accountId));
  if (raw === null) return null;
  const value: unknown = JSON.parse(raw);
  if (typeof value !== "object" || value === null) throw new Error("Saved transfer intent is invalid; refusing to create a replacement.");
  const intent = value as Partial<PendingTransferIntent>;
  if (intent.accountId !== accountId || typeof intent.idempotencyKey !== "string" || intent.idempotencyKey.length < 8 ||
      typeof intent.recipientId !== "string" || intent.recipientId.length === 0 || typeof intent.recipientUsername !== "string" || !Number.isSafeInteger(intent.coins) || Number(intent.coins) <= 0 ||
      !Number.isSafeInteger(intent.feeBasisPoints) || Number(intent.feeBasisPoints) < 0 || Number(intent.feeBasisPoints) > 9_999) {
    throw new Error("Saved transfer intent is invalid; refusing to create a replacement.");
  }
  return intent as PendingTransferIntent;
}

function removeMatchingPendingIntent(intent: PendingTransferIntent): boolean {
  try {
    return removeMatchingTransferIntent(window.localStorage, pendingIntentKey(intent.accountId), intent.idempotencyKey);
  } catch {
    return false;
  }
}

function isFeeChanged(error: unknown): boolean {
  return typeof error === "object" && error !== null && "code" in error && error.code === "COIN_TRANSFER_FEE_CHANGED";
}

export function CoinTransferForm() {
  const { viewer } = useSession();
  const accountId = viewer?.id ?? null;
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState<UserSummary[]>([]);
  const [amountInput, setAmountInput] = useState("");
  const [feeChanged, setFeeChanged] = useState(false);
  const [pendingIntent, setPendingIntent] = useState<PendingTransferIntent | null>(null);
  const [completedRecipientName, setCompletedRecipientName] = useState<string | null>(null);
  const [intentReadFailed, setIntentReadFailed] = useState(false);
  useEffect(() => {
    if (!accountId) { setPendingIntent(null); setIntentReadFailed(false); return; }
    try {
      const intent = readPendingIntent(accountId);
      setPendingIntent(intent);
      setIntentReadFailed(false);
      if (intent) {
        setSelected([]);
        setAmountInput(String(intent.coins));
      }
    } catch {
      setIntentReadFailed(true);
    }
  }, [accountId]);
  const coins = Number(amountInput);
  const validAmount = Number.isSafeInteger(coins) && coins > 0 && coins <= 100_000_000;
  const quote = useQuery({
    queryKey: ["coin-transfer-quote", coins],
    queryFn: () => coinsService.fetchCoinTransferQuote(coins),
    enabled: selected.length === 1 && validAmount,
    retry: false,
  });
  const transfer = useMutation({
    mutationFn: (intent: PendingTransferIntent) =>
      coinsService.transferCoins(intent.recipientId, intent.coins, intent.feeBasisPoints, intent.idempotencyKey),
    onSuccess: (receipt, intent) => {
      const removed = removeMatchingPendingIntent(intent);
      if (intent.accountId !== accountId) return;
      if (!removed) setIntentReadFailed(true);
      setCompletedRecipientName(intent.recipientUsername);
      setPendingIntent(null);
      setFeeChanged(false);
      queryClient.setQueryData(balanceKey, { coins: receipt.balance });
      void queryClient.invalidateQueries({ queryKey: activityKey });
    },
    onError: (error, intent) => {
      if (isFeeChanged(error)) {
        const removed = removeMatchingPendingIntent(intent);
        if (intent.accountId !== accountId) return;
        if (!removed) setIntentReadFailed(true);
        setPendingIntent(null);
        setFeeChanged(true);
        void queryClient.invalidateQueries({ queryKey: ["coin-transfer-quote", intent.coins] });
      }
    },
  });
  const submitTransfer = () => {
    if (!accountId) return;
    try {
      let intent = pendingIntent;
      if (!intent) {
        const recipient = selected[0];
        if (!recipient || !quote.data) return;
        intent = { accountId, idempotencyKey: createIdempotencyKey("coin-transfer"), recipientId: recipient.id, recipientUsername: recipient.username, coins, feeBasisPoints: quote.data.feeBasisPoints };
        window.localStorage.setItem(pendingIntentKey(accountId), JSON.stringify(intent));
        setPendingIntent(intent);
      }
      if (intent.accountId !== accountId) return;
      transfer.mutate(intent);
    } catch {
      setIntentReadFailed(true);
    }
  };
  const onToggle = (person: UserSummary) => {
    if (pendingIntent || intentReadFailed) return;
    setSelected((current) => togglePerson(current, person).slice(-1));
    setFeeChanged(false);
    transfer.reset();
  };
  const onAmountChange = (value: string) => {
    if (pendingIntent || intentReadFailed) return;
    setAmountInput(value);
    setFeeChanged(false);
    transfer.reset();
  };

  return (
    <section className={styles.section} aria-labelledby="coin-transfer-heading">
      <h2 id="coin-transfer-heading" className={styles.heading}>Send coins to a person</h2>
      <p className={styles.note}>Choose a Nantty user, enter an amount, and review the live fee quote before confirming.</p>
      {pendingIntent ? <p className={styles.notice} role="status">A transfer with {pendingIntent.coins.toLocaleString()} coins to {pendingIntent.recipientId} has an unresolved result. Retry that exact transfer before starting another.</p> : null}
      {intentReadFailed ? <p className={styles.error} role="alert">We couldn't safely read an earlier transfer. Reload or clear browser storage only after confirming its status with support.</p> : null}
      {!pendingIntent ? <PeoplePicker selected={selected} onToggle={onToggle} maximum={1} /> : null}
      <label className={styles.field}>
        <span>Coins to send</span>
        <input className={styles.input} type="number" min={1} max={100_000_000} step={1} inputMode="numeric" value={amountInput} onChange={(event) => onAmountChange(event.target.value)} disabled={pendingIntent !== null || intentReadFailed} />
      </label>
      {quote.isError ? <p className={styles.error} role="alert">{readErrorMessageForDisplay(quote.error)}</p> : null}
      {quote.data ? (
        <dl className={styles.quote} aria-label="Transfer quote">
          <div><dt>You send</dt><dd>{quote.data.coins.toLocaleString()} coins</dd></div>
          <div><dt>Transfer fee ({quote.data.feePercent.toFixed(2)}%)</dt><dd>{quote.data.feeCoins.toLocaleString()} coins</dd></div>
          <div><dt>Recipient receives</dt><dd>{quote.data.netCoins.toLocaleString()} coins</dd></div>
        </dl>
      ) : null}
      {feeChanged ? <p className={styles.notice} role="status">The fee changed. Review the refreshed quote before confirming again.</p> : null}
      {transfer.isError ? <p className={styles.error} role="alert">{readErrorMessageForDisplay(transfer.error)}</p> : null}
      {transfer.data ? (
        <p className={styles.success} role="status">Sent {transfer.data.coins.toLocaleString()} coins to @{completedRecipientName ?? "the recipient"}. They receive {transfer.data.netCoins.toLocaleString()} coins; your new balance is {transfer.data.balance.toLocaleString()} coins.</p>
      ) : null}
      <p className={styles.note}>Review the amount and recipient carefully. Coin transfers are recorded immediately.</p>
      <Button onClick={submitTransfer} busy={transfer.isPending} disabled={intentReadFailed || (!pendingIntent && (selected.length !== 1 || !validAmount || !quote.data || quote.isFetching)) || transfer.isSuccess}>
        {pendingIntent ? "Retry exact transfer" : "Confirm transfer"}
      </Button>
    </section>
  );
}
