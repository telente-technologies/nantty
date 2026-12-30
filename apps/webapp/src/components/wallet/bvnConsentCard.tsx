"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";

import styles from "@/components/escrow/escrow.module.css";
import { Button } from "@/components/ui/button";
import { readErrorMessageForDisplay, sendRequestToWebappServer } from "@/services/clientApi.service";
import { providerWalletQueryKeys, providerWalletService } from "@/services/providerWallet.service";
import { readHostedCheckoutUrl } from "@/utils/hostedCheckout.util";
import { presentPaymentProblem, readPaymentProblemCode } from "@/utils/paymentProblem.util";

interface BankValidationState {
  readonly status: "not_started" | "pending" | "verified" | "failed" | string;
  readonly verificationUrl?: string;
  readonly reference?: string;
}

const verificationHosts = ["connect.bachs.io"];
const validationQueryKey = ["payouts", "bank-validation"] as const;

function isTrustedConsentUrl(url: string): boolean {
  try {
    const parsed = new URL(url);
    return parsed.protocol === "https:" && verificationHosts.includes(parsed.hostname);
  } catch {
    return readHostedCheckoutUrl({ checkoutUrl: url, reference: "" }, window.location.origin) !== null;
  }
}

export function BvnConsentCard() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const levelQuery = useQuery({ queryKey: providerWalletQueryKeys.verification, queryFn: providerWalletService.fetchMyVerificationLevel, retry: false });
  const isNigeria = levelQuery.data?.country === "NG";
  const validation = useQuery({
    queryKey: validationQueryKey,
    queryFn: () => sendRequestToWebappServer<BankValidationState>("/api/v1/payments/payout-onboarding/me/bank-validation"),
    enabled: isNigeria,
    retry: false,
    refetchInterval: (query) => (query.state.data?.status === "pending" && query.state.dataUpdateCount < 40 ? 3_000 : false),
  });
  const start = useMutation({
    mutationFn: () => sendRequestToWebappServer<BankValidationState>("/api/v1/payments/payout-onboarding/me/bank-validation", {
      method: "POST",
      query: { returnTo: `${window.location.origin}/wallet/payouts` },
    }),
    onSuccess: async (started) => {
      if (started.verificationUrl && isTrustedConsentUrl(started.verificationUrl)) {
        window.location.assign(started.verificationUrl);
        return;
      }
      queryClient.setQueryData(validationQueryKey, started);
      await queryClient.invalidateQueries({ queryKey: providerWalletQueryKeys.verification });
    },
    onError: (error) => void presentPaymentProblem(error, (href) => router.push(href)),
  });

  if (!isNigeria || !validation.data || validation.data.status === "verified") return null;
  const status = validation.data.status;
  return (
    <section className={styles.notice} aria-labelledby="bvn-consent-title">
      <h2 id="bvn-consent-title" className={styles.noticeTitle}>{status === "pending" ? "Waiting for your identity check" : "Verify your identity for payouts"}</h2>
      <p className={styles.muted}>
        {status === "failed"
          ? "Our payment partner couldn't verify your details. Check that your legal name, BVN and bank account are in your own name, then try again."
          : "In Nigeria, your wallet and payouts are opened in your name with our licensed payment partner, Bachs. If they need more details, you'll finish on their secure page. We never see your bank login."}
      </p>
      {status === "pending" ? <p className={styles.muted} role="status">We&apos;re checking your details. This page updates on its own.</p> : null}
      <div>
        <Button busy={start.isPending} disabled={start.isSuccess && status === "pending"} onClick={() => start.mutate()}>
          {status === "pending" ? "Open the verification page again" : status === "failed" ? "Try again" : "Verify identity"}
        </Button>
      </div>
      {start.isError && !readPaymentProblemCode(start.error) ? <p className={styles.muted} role="alert">{readErrorMessageForDisplay(start.error)}</p> : null}
    </section>
  );
}
