"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";

import { usePaymentPoll } from "@/components/actions/paymentPoll.hook";
import { PaymentReturnStatus } from "@/components/actions/paymentReturnStatus";
import { coinPurchaseReturnPathStorageKey } from "@/components/live/coinPurchaseDialog";
import { useAuthStore } from "@/store/auth.store";
import { canDiscardPurchase, purchaseIntentStorageKey } from "@/utils/purchaseIntent.util";
import { coinsService } from "@/services/webActions.service";
import { readSafeRelativeRedirectPath } from "@/utils/safeRedirectPath.util";

function readStoredReturnPath(): string {
  try {
    return readSafeRelativeRedirectPath(window.sessionStorage.getItem(coinPurchaseReturnPathStorageKey), "/live");
  } catch {
    return "/live";
  }
}

function CoinPurchaseReturn() {
  const searchParams = useSearchParams();
  const reference = searchParams.get("reference") ?? searchParams.get("tx_ref") ?? "";
  const queryClient = useQueryClient();
  const userId = useAuthStore((state) => state.user?.id ?? null);
  const [returnPath, setReturnPath] = useState("/live");
  useEffect(() => setReturnPath(readStoredReturnPath()), []);
  const confirmation = usePaymentPoll({
    queryKey: ["coins", "purchase", userId, reference],
    enabled: Boolean(userId && reference),
    fetch: () => coinsService.confirmCoinPurchase(reference),
    readOutcome: (result) => (result.status === "pending" ? "pending" : result.status),
  });
  const state = confirmation.state;
  useEffect(() => {
    const verifiedStatus = confirmation.data?.status;
    if (!userId || (verifiedStatus !== "succeeded" && verifiedStatus !== "failed")) return;
    const key = purchaseIntentStorageKey(userId);
    try {
      if (canDiscardPurchase(sessionStorage.getItem(key), reference, verifiedStatus)) sessionStorage.removeItem(key);
    } catch {
      // Preserve the saved request if recovery storage cannot be read.
    }
    if (verifiedStatus !== "succeeded") return;
    void queryClient.invalidateQueries({ queryKey: ["coins", "balance", userId] });
    void queryClient.invalidateQueries({ queryKey: ["coins", "activity", userId] });
  }, [confirmation.data?.status, queryClient, userId, reference]);

  return (
    <>
    <PaymentReturnStatus
      state={state}
      notice={confirmation.notice}
      confirmingText="Confirming payment… This usually takes a few seconds."
      succeededTitle="Coins added"
      succeededText={`${confirmation.data?.coins.toLocaleString() ?? ""} coins are in your balance.`}
      failedText="We couldn't confirm this purchase. If you were charged, the coins will appear once the payment is confirmed."
      continueHref={returnPath}
      continueLabel="Continue"
    />
    {state === "failed" && reference && userId && confirmation.data?.status !== "failed" ? (
      <button type="button" onClick={() => void confirmation.refetch()}>Retry verification</button>
    ) : null}
    </>
  );
}

export default function CoinPurchaseReturnPage() {
  return (
    <Suspense fallback={null}>
      <CoinPurchaseReturn />
    </Suspense>
  );
}
