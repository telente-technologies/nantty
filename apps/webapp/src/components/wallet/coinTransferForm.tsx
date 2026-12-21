"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { PeoplePicker, togglePerson } from "@/components/messages/peoplePicker";
import { Button } from "@/components/ui/button";
import { createIdempotencyKey, isRetryableApiFailure, readErrorMessageForDisplay } from "@/services/clientApi.service";
import { coinsService } from "@/services/webActions.service";
import type { UserSummary } from "@/types";
import { useAuthStore } from "@/store/auth.store";

import styles from "./coinTransferForm.module.css";

const balanceKey = ["coins", "balance"] as const;
const activityKey = ["coins", "activity"] as const;

type TransferIntent = { recipientId: string; coins: number; feeBps: number; key: string };

function readTransferIntent(storageKey: string): TransferIntent | null {
  const raw = sessionStorage.getItem(storageKey);
  if (!raw) return null;
  const value = JSON.parse(raw) as Partial<TransferIntent>;
  if (typeof value.recipientId !== "string" || typeof value.key !== "string" ||
      !Number.isSafeInteger(value.coins) || !Number.isSafeInteger(value.feeBps)) {
    throw new Error("Invalid saved transfer");
  }
  return value as TransferIntent;
}

function isFeeChanged(error: unknown): boolean {
  return typeof error === "object" && error !== null && "code" in error && error.code === "COIN_TRANSFER_FEE_CHANGED";
}

export function CoinTransferForm() {
  const queryClient = useQueryClient();
  const userId = useAuthStore((state) => state.user?.id ?? null);
  const storageKey = userId ? `pending-coin-transfer:${userId}` : null;
  const [storageReady, setStorageReady] = useState(false);
  const [storageError, setStorageError] = useState(false);
  const [selected, setSelected] = useState<UserSummary[]>([]);
  const [amountInput, setAmountInput] = useState("");
  const [feeChanged, setFeeChanged] = useState(false);
  const idempotencyKey = useRef<string | null>(null);
  const intent = useRef<{ recipientId: string; coins: number; feeBps: number; key: string } | null>(null);
  const [uncertain, setUncertain] = useState(false);
  useEffect(() => {
    setStorageReady(false);
    setStorageError(false);
    setUncertain(false);
    intent.current = null;
    idempotencyKey.current = null;
    setSelected([]);
    setAmountInput("");
    if (!storageKey) return;
    try {
      const saved = readTransferIntent(storageKey);
      if (saved) {
        intent.current = saved;
        idempotencyKey.current = saved.key;
        setUncertain(true);
      }
      setStorageReady(true);
    } catch {
      setStorageError(true);
    }
  }, [storageKey]);

  const currentStorageKey = useRef(storageKey);
  currentStorageKey.current = storageKey;
  const clearIntent = (completedKey: string | null) => {
    if (completedKey) {
      try { sessionStorage.removeItem(completedKey); } catch { if (currentStorageKey.current === completedKey) setStorageError(true); }
    }
    if (currentStorageKey.current !== completedKey) return;
    intent.current = null;
    idempotencyKey.current = null;
    setUncertain(false);
  };
  const coins = Number(amountInput);
  const validAmount = Number.isSafeInteger(coins) && coins > 0 && coins <= 100_000_000;
  const quote = useQuery({
    queryKey: ["coin-transfer-quote", coins],
    queryFn: () => coinsService.fetchCoinTransferQuote(coins),
    enabled: selected.length === 1 && validAmount,
    retry: false,
  });
  const transfer = useMutation({
    mutationFn: (requestKey: string | null) => {
      if (!intent.current) {
        const recipient = selected[0];
        if (!recipient || !quote.data) throw new Error("Choose a recipient and refresh the transfer quote.");
        idempotencyKey.current ??= createIdempotencyKey("coin-transfer");
        if (!requestKey || !storageReady) throw new Error("Transfer recovery is unavailable.");
        const next = { recipientId: recipient.id, coins, feeBps: quote.data.feeBasisPoints, key: idempotencyKey.current };
        sessionStorage.setItem(requestKey, JSON.stringify(next));
        intent.current = next;
      }
      const request = intent.current;
      return coinsService.transferCoins(request.recipientId, request.coins, request.feeBps, request.key);
    },
    onSuccess: (receipt, requestKey) => {
      clearIntent(requestKey);
      if (currentStorageKey.current !== requestKey) return;
      setFeeChanged(false);
      queryClient.setQueryData(balanceKey, { coins: receipt.balance });
      void queryClient.invalidateQueries({ queryKey: activityKey });
    },
    onError: (error, requestKey) => {
      if (currentStorageKey.current !== requestKey) {
        if (!isRetryableApiFailure(error)) clearIntent(requestKey);
        return;
      }
      if ((isRetryableApiFailure(error) || (uncertain && !isFeeChanged(error))) && intent.current) {
        setUncertain(true);
        return;
      }
      clearIntent(requestKey);
      if (isFeeChanged(error)) {
        idempotencyKey.current = null;
        setFeeChanged(true);
        void queryClient.invalidateQueries({ queryKey: ["coin-transfer-quote", coins] });
      }
    },
  });
  const onToggle = (person: UserSummary) => {
    setSelected((current) => togglePerson(current, person).slice(-1));
    setFeeChanged(false);
    idempotencyKey.current = null;
    transfer.reset();
  };
  const onAmountChange = (value: string) => {
    setAmountInput(value);
    setFeeChanged(false);
    idempotencyKey.current = null;
    transfer.reset();
  };

  return (
    <section className={styles.section} aria-labelledby="coin-transfer-heading">
      <h2 id="coin-transfer-heading" className={styles.heading}>Send coins to a person</h2>
      <p className={styles.note}>Choose a Nantty user, enter an amount, and review the live fee quote before confirming.</p>
      <fieldset disabled={uncertain || transfer.isPending}>
      <PeoplePicker selected={selected} onToggle={onToggle} maximum={1} />
      <label className={styles.field}>
        <span>Coins to send</span>
        <input className={styles.input} type="number" min={1} max={100_000_000} step={1} inputMode="numeric" value={amountInput} onChange={(event) => onAmountChange(event.target.value)} />
      </label>
      {quote.isError ? <p className={styles.error} role="alert">{readErrorMessageForDisplay(quote.error)}</p> : null}
      </fieldset>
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
        <p className={styles.success} role="status">Sent {transfer.data.coins.toLocaleString()} coins to @{selected[0]?.username}. They receive {transfer.data.netCoins.toLocaleString()} coins; your new balance is {transfer.data.balance.toLocaleString()} coins.</p>
      ) : null}
      <p className={styles.note}>Review the amount and recipient carefully. Coin transfers are final once confirmed.</p>
      {storageError ? <p role="alert">Transfer recovery storage is unavailable. Check your browser storage before sending.</p> : null}
      {uncertain && intent.current ? <p role="status">Pending transfer of {intent.current.coins.toLocaleString()} coins to account {intent.current.recipientId}.</p> : null}
      {uncertain ? <p role="status">The transfer outcome is unknown. Retry the same transfer to recover its result.</p> : null}
      <Button onClick={() => transfer.mutate(storageKey)} busy={transfer.isPending} disabled={!storageReady || storageError || (!uncertain && (selected.length !== 1 || !validAmount || !quote.data || quote.isFetching || transfer.isSuccess))}>
        {uncertain ? "Retry same transfer" : "Confirm transfer"}
      </Button>
    </section>
  );
}
