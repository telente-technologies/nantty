"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useAuthStore } from "@/store/auth.store";
import { coinPurchaseIntentKey, readCoinPurchaseIntent, migrateLegacyCoinPurchaseIntent } from "@/utils/coinPurchaseIntent.util";

import { CountryRequiredPicker, isCountryRequiredError } from "@/components/commerce/countryRequiredPicker";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/feedback";
import { CoinIcon } from "@/components/ui/icons";
import { ModalDialog } from "@/components/ui/modalDialog";
import { createIdempotencyKey, isRetryableApiFailure, WebappRequestError, readErrorMessageForDisplay } from "@/services/clientApi.service";
import { coinsService } from "@/services/webActions.service";
import { formatMoneyForDisplay } from "@/utils/formatMoney.util";
import { openHostedCheckout } from "@/utils/hostedCheckout.util";
import { presentPaymentProblem, readPaymentProblemCode } from "@/utils/paymentProblem.util";

import styles from "@/components/actions/actionDialogs.module.css";

export const coinPurchaseReturnPathStorageKey = "nantty.coins.returnPath";

export function CoinPurchaseDialog({ isOpen, onClose, coinsNeeded }: { readonly isOpen: boolean; readonly onClose: () => void; readonly coinsNeeded?: number }) {
  const [selectedPackageId, setSelectedPackageId] = useState<string | null>(null);
  const userId = useAuthStore((state) => state.user?.id ?? null);
  const currentUser = useRef(userId);
  currentUser.current = userId;
  const [readyUser, setReadyUser] = useState<string | null>(null);
  const [storageError, setStorageError] = useState(false);
  const [pendingPackage, setPendingPackage] = useState<string | null>(null);
  const [recoveryNotice, setRecoveryNotice] = useState("");
  useEffect(() => {
    setReadyUser(null);
    setStorageError(false);
    setPendingPackage(null);
    setSelectedPackageId(null);
    setRecoveryNotice("");
    setCountryNeeded(false);
    setBlockedCheckout(false);
    if (!userId) return;
    try {
      migrateLegacyCoinPurchaseIntent(sessionStorage, userId);
      const prefix = `pending-coin-purchase:${encodeURIComponent(userId)}:`;
      for (let i = 0; i < sessionStorage.length; i += 1) {
        const key = sessionStorage.key(i);
        if (!key?.startsWith(prefix)) continue;
        const raw = sessionStorage.getItem(key);
        if (raw !== null && !readCoinPurchaseIntent(raw)) throw new Error("Invalid saved purchase.");
        const packageId = decodeURIComponent(key.slice(prefix.length));
        setPendingPackage(packageId);
        setSelectedPackageId(packageId);
        break;
      }
      setReadyUser(userId);
    } catch { setStorageError(true); }
  }, [userId]);
  const router = useRouter();
  const [countryNeeded, setCountryNeeded] = useState(false);
  const [blockedCheckout, setBlockedCheckout] = useState(false);
  const packagesQuery = useQuery({ queryKey: ["coins", "packages", "web"], queryFn: coinsService.fetchWebCoinPackages, enabled: isOpen, retry: false });
  const purchaseMutation = useMutation({
    mutationFn: async ({ packageId, owner }: { packageId: string; owner: string }) => {
      if (owner !== currentUser.current || readyUser !== owner || storageError) throw new Error("Purchase recovery unavailable.");
      const key = coinPurchaseIntentKey(owner, packageId);
      const raw = sessionStorage.getItem(key);
      const saved = readCoinPurchaseIntent(raw);
      if (raw !== null && !saved) throw new Error("Invalid saved purchase.");
      const intent = saved ?? { key: createIdempotencyKey("coins"), reference: null };
      if (!saved) sessionStorage.setItem(key, JSON.stringify(intent));
      if (owner === currentUser.current) setPendingPackage(packageId);
      try {
        const checkout = await coinsService.startCoinPurchase(packageId, intent.key);
        sessionStorage.setItem(key, JSON.stringify({ ...intent, reference: checkout.reference }));
        return checkout;
      } catch (error) {
        if (!intent.reference && error instanceof WebappRequestError && [400, 403, 404, 422].includes(error.status) && !isRetryableApiFailure(error)) {
          sessionStorage.removeItem(key);
          if (owner === currentUser.current) setPendingPackage(null);
        }
        throw error;
      }
    },
    onSuccess: (checkout, request) => {
      if (request.owner !== currentUser.current) return;
      try {
        window.sessionStorage.setItem(coinPurchaseReturnPathStorageKey, `${window.location.pathname}${window.location.search}`);
      } catch {
        setBlockedCheckout(false);
      }
      if (openHostedCheckout(checkout) === "blocked") setBlockedCheckout(true);
    },
    onError: (error, request) => {
      if (request.owner !== currentUser.current) return;
      setCountryNeeded(isCountryRequiredError(error));
      void presentPaymentProblem(error, (href) => router.push(href));
    },
  });

  return (
    <ModalDialog
      isOpen={isOpen}
      onClose={onClose}
      title="Get coins"
      description={coinsNeeded ? `You need ${coinsNeeded} more coins for this donation.` : "Coins support creators during live conversations. Pay by card, bank transfer or USSD in a secure window."}
      tone="brand"
      icon={<CoinIcon size={24} />}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Not now
          </Button>
          <Button onClick={() => selectedPackageId && userId && purchaseMutation.mutate({ packageId: selectedPackageId, owner: userId })} disabled={!selectedPackageId || !userId || readyUser !== userId || storageError || countryNeeded} busy={purchaseMutation.isPending}>
            Continue to checkout
          </Button>
        </>
      }
    >
      {countryNeeded ? (
        <CountryRequiredPicker
          onSaved={() => {
            setCountryNeeded(false);
            if (selectedPackageId && userId) purchaseMutation.mutate({ packageId: selectedPackageId, owner: userId });
          }}
        />
      ) : packagesQuery.isLoading ? (
        <div className={styles.optionList}>
          {[0, 1, 2, 3].map((index) => (
            <Skeleton key={index} height={52} />
          ))}
        </div>
      ) : (
        <fieldset className={styles.optionList}>
          <legend className="visuallyHidden">Coin packs</legend>
          {packagesQuery.data?.map((coinPackage) => (
            <label key={coinPackage.id} className={styles.option}>
              <input type="radio" name="coin-pack" disabled={Boolean(pendingPackage) || purchaseMutation.isPending} checked={selectedPackageId === coinPackage.id} onChange={() => setSelectedPackageId(coinPackage.id)} />
              <CoinIcon size={20} />
              <span className={styles.optionText}>
                <span className={styles.optionTitle}>{(coinPackage.coins + (coinPackage.bonusCoins ?? 0)).toLocaleString()} coins</span>
                {coinPackage.bonusCoins ? <span className={styles.optionMeta}>Includes {coinPackage.bonusCoins} bonus</span> : null}
                {coinPackage.billingNote ? <span className={styles.optionMeta}>{coinPackage.billingNote}</span> : null}
              </span>
              <strong>{formatMoneyForDisplay(coinPackage.price)}</strong>
            </label>
          ))}
        </fieldset>
      )}
      {storageError ? <p role="alert">Purchase recovery storage is unavailable.</p> : null}
      {pendingPackage ? <p role="status">Resume the pending checkout before starting another purchase.</p> : null}
      {pendingPackage && userId ? <Button variant="secondary" onClick={async () => {
        const owner = userId;
        const key = coinPurchaseIntentKey(owner, pendingPackage);
        try {
          const intent = readCoinPurchaseIntent(sessionStorage.getItem(key));
          if (!intent?.reference) { setRecoveryNotice("Retry checkout to recover its reference first."); return; }
          const result = await coinsService.confirmCoinPurchase(intent.reference);
          if (owner !== currentUser.current) return;
          if (result.status === "pending") { setRecoveryNotice("Payment is still pending."); return; }
          if (result.status !== "succeeded" && result.status !== "failed") return;
          sessionStorage.removeItem(key);
          setPendingPackage(null);
          setSelectedPackageId(null);
          setRecoveryNotice("Previous checkout resolved.");
        } catch { setRecoveryNotice("Unable to verify the previous checkout."); }
      }}>Check previous checkout</Button> : null}
      {recoveryNotice ? <p role="status">{recoveryNotice}</p> : null}
      {packagesQuery.isError ? <p role="alert">Unable to load coin packages.</p> : null}
      <p className={styles.muted}>Coins are digital items. They can't be withdrawn or exchanged for cash.</p>
      {blockedCheckout ? (
        <p className={styles.error} role="alert">
          We couldn&apos;t open the secure payment page. Try again in a moment.
        </p>
      ) : null}
      {purchaseMutation.isError && !countryNeeded && !readPaymentProblemCode(purchaseMutation.error) ? (
        <p className={styles.error} role="alert">
          {readErrorMessageForDisplay(purchaseMutation.error)}
        </p>
      ) : null}
    </ModalDialog>
  );
}
