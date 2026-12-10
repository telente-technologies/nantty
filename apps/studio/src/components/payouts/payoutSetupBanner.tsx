"use client";

import Link from "next/link";

import { formatMoneyForDisplay } from "@/utils/formatMoney.util";

import styles from "./payoutOnboarding.module.css";
import { usePayoutStateQuery } from "./payoutStateQuery.hook";

export function PayoutSetupBanner() {
  const { data: state } = usePayoutStateQuery();
  if (!state || state.status === "verified") return null;
  const isReady = state.accountStatus === "documentsRequired" && state.status === "in_progress";
  const title = state.status === "pending_review" ? "Payouts are in review" : state.status === "action_needed" ? "Action needed on your payouts" : isReady ? (state.pendingWithdrawable && state.pendingWithdrawable.amountMinor > 0 ? `Verify your ID to withdraw ${formatMoneyForDisplay(state.pendingWithdrawable)}` : "Verify your ID to withdraw") : state.completedSteps.length === 0 ? "Set up payouts to receive creator earnings" : "Finish payout setup";
  return (
    <div className={styles.banner}>
      <div className={styles.bannerText}>
        <strong>{title}</strong>
        <p className={styles.muted}>Eligible creator earnings remain tracked while you complete this step. Verified identity and payout details are required to withdraw; this setup also covers your seller earnings.</p>
      </div>
      <Link href="/earnings" className={styles.bannerLink}>{state.status === "action_needed" ? "See what's needed" : "Continue"}</Link>
    </div>
  );
}
