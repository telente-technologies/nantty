"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { useAuthStore } from "@/store/auth.store";
import { createIdempotencyKey, isRetryableApiFailure, readErrorMessageForDisplay } from "@/services/clientApi.service";
import { coinsService } from "@/services/webActions.service";
import { formatMoneyForDisplay } from "@/utils/formatMoney.util";

import styles from "@/app/(app)/wallet/page.module.css";

type Intent = { coins: number; cashMinor: number; key: string };

function readIntent(key: string): Intent | null {
  const raw = sessionStorage.getItem(key);
  if (!raw) return null;
  const value = JSON.parse(raw) as Partial<Intent>;
  if (!Number.isSafeInteger(value.coins) || !Number.isSafeInteger(value.cashMinor) ||
      typeof value.key !== "string" || (value.coins ?? 0) <= 0 || (value.cashMinor ?? 0) <= 0) throw new Error("Invalid saved conversion");
  return value as Intent;
}

export function EarnedCoinConversionForm({ earnedCoins }: { readonly earnedCoins: number }) {
  const client = useQueryClient();
  const userId = useAuthStore((state) => state.user?.id ?? null);
  const storageKey = userId ? `pending-coin-conversion:${userId}` : null;
  const currentStorageKey = useRef(storageKey);
  currentStorageKey.current = storageKey;
  const intent = useRef<Intent | null>(null);
  const [ready, setReady] = useState(false);
  const [storageError, setStorageError] = useState(false);
  const [uncertain, setUncertain] = useState(false);
  const [amount, setAmount] = useState("");
  useEffect(() => {
    setReady(false);
    setStorageError(false);
    setUncertain(false);
    setAmount("");
    intent.current = null;
    if (!storageKey) return;
    try {
      intent.current = readIntent(storageKey);
      setUncertain(Boolean(intent.current));
      setReady(true);
    } catch {
      setStorageError(true);
    }
  }, [storageKey]);
  const coins = Number(amount);
  const valid = Number.isSafeInteger(coins) && coins > 0 && coins <= earnedCoins && coins <= 100_000_000;
  const quote = useQuery({
    queryKey: ["earned-conversion-quote", userId, coins],
    queryFn: () => coinsService.quoteEarnedConversion(coins),
    enabled: Boolean(userId) && valid && !uncertain,
    retry: false, staleTime: 0,
  });
  const canConfirm = valid && quote.isSuccess && !quote.isFetching && quote.data.coins === coins &&
    quote.data.netPayable.amountMinor >= quote.data.minimumPayout.amountMinor;
  const convert = useMutation({
    mutationFn: async (requestKey: string | null) => {
      if (!requestKey || requestKey !== currentStorageKey.current || !ready || storageError) throw new Error("Conversion recovery is unavailable.");
      if (!intent.current) {
        if (!canConfirm || !quote.data) throw new Error("Review a current conversion quote.");
        const next = { coins, cashMinor: quote.data.cash.amountMinor, key: createIdempotencyKey("coin-conversion") };
        sessionStorage.setItem(requestKey, JSON.stringify(next));
        intent.current = next;
      }
      return coinsService.convertEarnedCoins(intent.current.coins, intent.current.cashMinor, intent.current.key);
    },
    onSuccess: (_receipt, requestKey) => {
      if (requestKey) {
        try { sessionStorage.removeItem(requestKey); } catch { if (requestKey === currentStorageKey.current) setStorageError(true); return; }
      }
      if (requestKey !== currentStorageKey.current) return;
      intent.current = null;
      setUncertain(false);
      setAmount("");
      void client.invalidateQueries({ queryKey: ["coins"] });
    },
    onError: (error, requestKey) => {
      if (requestKey !== currentStorageKey.current || !intent.current) return;
      const code = typeof error === "object" && error !== null && "code" in error ? error.code : null;
      if (!uncertain && !isRetryableApiFailure(error) &&
          (code === "CONVERSION_RATE_CHANGED" || code === "BELOW_MINIMUM_PAYOUT" || code === "INSUFFICIENT_EARNED_COINS")) {
        try { if (requestKey) sessionStorage.removeItem(requestKey); } catch { setStorageError(true); return; }
        intent.current = null;
        void quote.refetch();
        return;
      }
      setUncertain(true);
    },
  });
  if (earnedCoins <= 0 && !uncertain && !storageError) return null;
  return (
    <section className={styles.form} aria-label="Convert creator-earned coins">
      <h2 className={styles.sectionTitle}>Convert creator-earned coins</h2>
      <p className={styles.note}>{earnedCoins.toLocaleString()} eligible earned coins. Purchased and transferred coins cannot be converted.</p>
      <label className={styles.field}>Coins to convert
        <input className={styles.input} type="number" min={1} max={earnedCoins} step={1} value={amount}
          disabled={uncertain || convert.isPending} onChange={(event) => setAmount(event.target.value)} />
      </label>
      {quote.isFetching && !uncertain ? <p role="status">Loading quote…</p> : null}
      {quote.isError && !uncertain ? <p className={styles.error} role="alert">{readErrorMessageForDisplay(quote.error)}</p> : null}
      {quote.data && valid && !uncertain ? (
        <dl>
          <dt>Rate per coin</dt><dd>{formatMoneyForDisplay(quote.data.valuePerCoin)}</dd>
          <dt>Gross</dt><dd>{formatMoneyForDisplay(quote.data.cash)}</dd>
          <dt>Conversion fee</dt><dd>{formatMoneyForDisplay(quote.data.conversionFee)}</dd>
          <dt>Held at conversion</dt><dd>{formatMoneyForDisplay(quote.data.held)}</dd>
          <dt>Net payable</dt><dd>{formatMoneyForDisplay(quote.data.netPayable)}</dd>
          <dt>Minimum</dt><dd>{formatMoneyForDisplay(quote.data.minimumPayout)}</dd>
        </dl>
      ) : null}
      <p className={styles.note}>Withdrawal fees and holds are assessed separately.</p>
      {storageError ? <p role="alert">Conversion recovery storage is unavailable.</p> : null}
      {uncertain ? <p role="status">A conversion is awaiting confirmation. Retry the same request to recover its result.</p> : null}
      {convert.isError ? <p role="alert" className={styles.error}>{readErrorMessageForDisplay(convert.error)}</p> : null}
      {convert.isSuccess ? <p role="status">Converted to creator earnings payable.</p> : null}
      <button type="button" className={styles.primary} disabled={!ready || storageError || convert.isPending || (!uncertain && !canConfirm)} onClick={() => convert.mutate(storageKey)}>
        {uncertain ? "Retry same conversion" : "Confirm conversion"}
      </button>
    </section>
  );
}
