"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import { SignInRequiredState } from "@/components/auth/signInRequiredState";
import { useSession } from "@/components/providers/sessionProvider";
import { showToast } from "@/components/ui/toast";
import { CoinPurchaseDialog } from "@/components/live/coinPurchaseDialog";
import { coinsService } from "@/services/webActions.service";
import { createIdempotencyKey, isRetryableApiFailure, WebappRequestError, readErrorMessageForDisplay } from "@/services/clientApi.service";

import { parseLiveDonationIntent, type LiveDonationIntent } from "@/utils/liveDonationIntent.util";

import panelStyles from "./livePanels.module.css";

export function LiveCoinDonationPanel({ liveId, hostName }: { readonly liveId: string; readonly hostName: string }) {
  const { viewer } = useSession();
  return <LiveCoinDonationForm key={`${viewer?.id ?? "guest"}:${liveId}`} liveId={liveId} hostName={hostName} viewerId={viewer?.id ?? null} />;
}

function LiveCoinDonationForm({ liveId, hostName, viewerId }: { readonly liveId: string; readonly hostName: string; readonly viewerId: string | null }) {
  const queryClient = useQueryClient();
  const storageKey = viewerId ? `pending-live-donation:${viewerId}:${liveId}` : null;
  const pending = useRef<LiveDonationIntent | null>(null);
  const [recovering, setRecovering] = useState(false);
  const [storageError, setStorageError] = useState(false);
  const [ready, setReady] = useState(false);
  useEffect(() => {
    if (!storageKey) return;
    try {
      pending.current = parseLiveDonationIntent(sessionStorage.getItem(storageKey));
      setRecovering(Boolean(pending.current));
      if (pending.current) setAmount(String(pending.current.coins));
      setReady(true);
    } catch { setStorageError(true); }
  }, [storageKey]);
  const [amount, setAmount] = useState("50");
  const [isCoinStoreOpen, setIsCoinStoreOpen] = useState(false);
  const balance = useQuery({ queryKey: ["coins", "balance", viewerId], queryFn: coinsService.fetchCoinBalance, enabled: viewerId !== null, retry: false });
  const donation = useMutation({
    mutationFn: (coins: number) => {
      if (!storageKey || !ready || storageError) throw new Error("Donation recovery is unavailable.");
      if (!pending.current) {
        const intent = { coins, key: createIdempotencyKey("coin-donation") };
        sessionStorage.setItem(storageKey, JSON.stringify(intent));
        pending.current = intent;
      }
      setRecovering(true);
      return coinsService.sendTip({ targetType: "live", targetId: liveId, coins: pending.current.coins }, pending.current.key);
    },
    onSuccess: (receipt) => {
      if (storageKey) {
        try { sessionStorage.removeItem(storageKey); } catch { setStorageError(true); return; }
      }
      pending.current = null;
      setRecovering(false);
      void queryClient.invalidateQueries({ queryKey: ["coins"] });
      showToast({ text: `You donated ${receipt.coins.toLocaleString()} coins to ${hostName}.` });
      setAmount("50");
    },
    onError: (error) => {
      if (error instanceof WebappRequestError && [400, 403, 404, 422].includes(error.status) && !isRetryableApiFailure(error)) {
        if (storageKey) {
          try { sessionStorage.removeItem(storageKey); } catch { setStorageError(true); return; }
        }
        pending.current = null;
        setRecovering(false);
        if (error.code === "INSUFFICIENT_COINS") { setIsCoinStoreOpen(true); return; }
      }
      showToast({ text: readErrorMessageForDisplay(error), tone: "error" });
    },
  });
  const parsedAmount = Number(amount);
  const isValid = Number.isSafeInteger(parsedAmount) && parsedAmount > 0 && parsedAmount <= 100_000;

  return (
    <section className={panelStyles.donationPanel} aria-labelledby="live-donation-title">
      <div className={panelStyles.donationHeading}>
        <h2 id="live-donation-title" className={panelStyles.sectionTitle}>Support this live</h2>
        <button type="button" className={panelStyles.balance} onClick={() => requireAuthThen(() => setIsCoinStoreOpen(true), "Sign in to get coins.")}>
          {viewerId ? `${(balance.data?.coins ?? 0).toLocaleString()} coins` : "Get coins"}
        </button>
      </div>
      {viewerId === null ? <SignInRequiredState title="Sign in to donate coins" description={`Sign in to support ${hostName} during this live.`} /> : (
        <form className={panelStyles.donationForm} onSubmit={(event) => {
          event.preventDefault();
          if (isValid && ready && !storageError && !donation.isPending) requireAuthThen(() => donation.mutate(parsedAmount), "Sign in to donate coins.");
        }}>
          <label htmlFor="live-coin-donation-amount">Coin amount</label>
          <div className={panelStyles.donationControls}>
            <input id="live-coin-donation-amount" inputMode="numeric" pattern="[0-9]*" min={1} max={100_000} step={1} value={amount} disabled={recovering || donation.isPending} onChange={(event) => setAmount(event.target.value.replace(/\D/g, "").slice(0, 6))} />
            <button type="submit" className={panelStyles.chatSend} disabled={!isValid || !ready || storageError || donation.isPending}>
              {donation.isPending ? "Sending…" : recovering ? "Retry donation" : "Donate coins"}
            </button>
          </div>
          {recovering ? <p role="status">A donation is awaiting confirmation. Retry to recover the same result.</p> : null}
          {storageError ? <p role="alert">Donation recovery storage is unavailable.</p> : null}
          <p className={panelStyles.donationNotice}>Donations are charged in coins and are final. No gifts or game contributions.</p>
        </form>
      )}
      <CoinPurchaseDialog isOpen={isCoinStoreOpen} onClose={() => setIsCoinStoreOpen(false)} />
    </section>
  );
}
