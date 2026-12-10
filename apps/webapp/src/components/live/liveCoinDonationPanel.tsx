"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import { SignInRequiredState } from "@/components/auth/signInRequiredState";
import { useSession } from "@/components/providers/sessionProvider";
import { showToast } from "@/components/ui/toast";
import { CoinPurchaseDialog } from "@/components/live/coinPurchaseDialog";
import { coinsService } from "@/services/webActions.service";
import { WebappRequestError, readErrorMessageForDisplay } from "@/services/clientApi.service";

import panelStyles from "./livePanels.module.css";

const balanceKey = ["coins", "balance"] as const;

export function LiveCoinDonationPanel({ liveId, hostName }: { readonly liveId: string; readonly hostName: string }) {
  const { viewer } = useSession();
  const queryClient = useQueryClient();
  const [amount, setAmount] = useState("50");
  const [isCoinStoreOpen, setIsCoinStoreOpen] = useState(false);
  const balance = useQuery({ queryKey: balanceKey, queryFn: coinsService.fetchCoinBalance, enabled: viewer !== null, retry: false });
  const donation = useMutation({
    mutationFn: (coins: number) => coinsService.sendTip({ targetType: "live", targetId: liveId, coins }),
    onSuccess: (receipt) => {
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
          if (isValid && !donation.isPending) requireAuthThen(() => donation.mutate(parsedAmount), "Sign in to donate coins.");
        }}>
          <label htmlFor="live-coin-donation-amount">Coin amount</label>
          <div className={panelStyles.donationControls}>
            <input id="live-coin-donation-amount" inputMode="numeric" pattern="[0-9]*" min={1} max={100_000} step={1} value={amount} onChange={(event) => setAmount(event.target.value.replace(/\D/g, "").slice(0, 6))} />
            <button type="submit" className={panelStyles.chatSend} disabled={!isValid || donation.isPending}>
              {donation.isPending ? "Sending…" : "Donate coins"}
            </button>
          </div>
          <p className={panelStyles.donationNotice}>Donations are charged in coins and are final. No gifts or game contributions.</p>
        </form>
      )}
      <CoinPurchaseDialog isOpen={isCoinStoreOpen} onClose={() => setIsCoinStoreOpen(false)} />
    </section>
  );
}
