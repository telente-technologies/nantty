"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import { SignInRequiredState } from "@/components/auth/signInRequiredState";
import { useSession } from "@/components/providers/sessionProvider";
import { showToast } from "@/components/ui/toast";
import { CoinPurchaseDialog } from "@/components/live/coinPurchaseDialog";
import { coinsService } from "@/services/webActions.service";
import { createIdempotencyKey, WebappRequestError, readErrorMessageForDisplay } from "@/services/clientApi.service";
import { clearPendingLiveDonation, readPendingLiveDonation, savePendingLiveDonation } from "@/utils/pendingLiveDonation.util";
import type { PendingLiveDonation } from "@/utils/pendingLiveDonation.util";

import panelStyles from "./livePanels.module.css";

const balanceKey = ["coins", "balance"] as const;

export function LiveCoinDonationPanel({ liveId, hostName }: { readonly liveId: string; readonly hostName: string }) {
  const { viewer } = useSession();
  const queryClient = useQueryClient();
  const [amount, setAmount] = useState("50");
  const [isCoinStoreOpen, setIsCoinStoreOpen] = useState(false);
  const [pending, setPending] = useState<PendingLiveDonation | null>(null);
  const [ready, setReady] = useState(false);
  const accountId = viewer?.id ?? null;
  useEffect(() => {
    setReady(false);
    setPending(null);
    if (!accountId) return;
    try {
      const saved = readPendingLiveDonation(window.sessionStorage, accountId, liveId);
      setPending(saved);
      if (saved) setAmount(String(saved.coins));
      setReady(true);
    } catch {
      showToast({ text: "Unable to recover your pending donation. Refresh and try again.", tone: "error" });
    }
  }, [accountId, liveId]);
  const balance = useQuery({ queryKey: balanceKey, queryFn: coinsService.fetchCoinBalance, enabled: viewer !== null, retry: false });
  const donation = useMutation({
    mutationFn: ({ coins, senderId, targetId }: { coins: number; senderId: string; targetId: string }) => {
      if (!ready) throw new Error("Donation is not ready.");
      const saved = readPendingLiveDonation(window.sessionStorage, senderId, targetId);
      if (saved && saved.coins !== coins) throw new Error("Retry the pending donation first.");
      const attempt = saved ?? { coins, idempotencyKey: createIdempotencyKey("live-donation") };
      savePendingLiveDonation(window.sessionStorage, senderId, targetId, attempt);
      setPending(attempt);
      return coinsService.sendTip({ targetType: "live", targetId, coins }, attempt.idempotencyKey);
    },
    onSuccess: (receipt, attempt) => {
      try { clearPendingLiveDonation(window.sessionStorage, attempt.senderId, attempt.targetId); } catch {}
      if (accountId !== attempt.senderId || liveId !== attempt.targetId) return;
      setPending(null);
      queryClient.setQueryData(balanceKey, { coins: receipt.balance });
      showToast({ text: `You donated ${receipt.coins.toLocaleString()} coins to ${hostName}.` });
      setAmount("50");
    },
    onError: (error) => {
      if (error instanceof WebappRequestError && error.code === "INSUFFICIENT_COINS") {
        setIsCoinStoreOpen(true);
        return;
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
          {viewer ? `${(balance.data?.coins ?? 0).toLocaleString()} coins` : "Get coins"}
        </button>
      </div>
      {viewer === null ? <SignInRequiredState title="Sign in to donate coins" description={`Sign in to support ${hostName} during this live.`} /> : (
        <form className={panelStyles.donationForm} onSubmit={(event) => {
          event.preventDefault();
          if (isValid && !donation.isPending) requireAuthThen(() => { if (accountId) donation.mutate({ coins: parsedAmount, senderId: accountId, targetId: liveId }); }, "Sign in to donate coins.");
        }}>
          <label htmlFor="live-coin-donation-amount">Coin amount</label>
          <div className={panelStyles.donationControls}>
            <input id="live-coin-donation-amount" inputMode="numeric" pattern="[0-9]*" min={1} max={100_000} step={1} disabled={pending !== null || donation.isPending} value={amount} onChange={(event) => setAmount(event.target.value.replace(/\D/g, "").slice(0, 6))} />
            <button type="submit" className={panelStyles.chatSend} disabled={!ready || !isValid || donation.isPending}>
              {donation.isPending ? "Sending…" : pending ? "Retry donation" : "Donate coins"}
            </button>
          </div>
          {pending ? <p role="status">A donation is awaiting confirmation. Retry to check the same request.</p> : null}
          <p className={panelStyles.donationNotice}>Donations are charged in coins and are final. No gifts or game contributions.</p>
        </form>
      )}
      <CoinPurchaseDialog isOpen={isCoinStoreOpen} onClose={() => setIsCoinStoreOpen(false)} />
    </section>
  );
}
