"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";

import { useAuthStore } from "@/store/auth.store";
import { ErrorState } from "@/components/ui/feedback";
import { ListRowsSkeleton } from "@/components/ui/pageSkeletons";
import { creatorProgramService } from "@/services/creatorProgram.service";

import { applicationDecision, canReapply, requirementIsAvailable } from "@/utils/creatorEligibility.util";

import styles from "./page.module.css";

const BENEFITS: readonly { readonly title: string; readonly body: string }[] = [
  { title: "Go live", body: "Host live shows, pin products and chat with your audience in real time." },
  { title: "Receive coin donations", body: "Fans can donate coins during your lives. Eligible creator earnings follow Nantty’s payout rules." },
  { title: "Earn affiliate commissions", body: "Promote sellers' products and earn a commission on every confirmed sale." },
  { title: "Fan subscriptions", body: "Offer monthly plans with perks for your most loyal followers." },
];

export default function CreatorProgramPage() {
  const userId = useAuthStore((state) => state.user?.id ?? null);
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 30_000);
    return () => window.clearInterval(timer);
  }, []);
  const eligibility = useQuery({ queryKey: ["creator", "eligibility", userId], enabled: Boolean(userId), queryFn: () => creatorProgramService.fetchMyCreatorEligibility(), refetchInterval: 60_000 });
  const application = useQuery({ queryKey: ["creator", "application", userId], enabled: Boolean(userId), queryFn: () => creatorProgramService.fetchMyCreatorApplication() });
  const rules = useQuery({ queryKey: ["creator", "revenue-rules"], queryFn: () => creatorProgramService.fetchCreatorRevenueRules() });
  if (!userId) return <ErrorState description="Sign in to check creator eligibility." onRetry={() => {}} />;
  if (eligibility.isLoading) return <ListRowsSkeleton label="Loading creator program" rows={5} />;
  if (eligibility.isError) return <ErrorState description="We couldn't load the creator program." error={eligibility.error} onRetry={() => void eligibility.refetch()} />;
  if (!eligibility.data) return <ErrorState description="Creator eligibility is unavailable right now." onRetry={() => void eligibility.refetch()} />;
  if (application.isLoading) return <ListRowsSkeleton label="Loading application status" rows={3} />;
  if (application.isError) return <ErrorState description="Could not load application status." error={application.error} onRetry={() => void application.refetch()} />;
  const status = application.data?.status;
  const decision = applicationDecision(eligibility.data, now);
  const reapplyAvailable = canReapply(application.data?.reapplyAvailableAt, now);
  return (
    <div className={styles.page}>
      <h1 className={styles.title}>Creator program</h1>
      <section className={styles.section} aria-label="Benefits">
        {BENEFITS.map((benefit) => (
          <div key={benefit.title} className={styles.card}>
            <span className={styles.rowTitle}>{benefit.title}</span>
            <span className={styles.rowMeta}>{benefit.body}</span>
          </div>
        ))}
      </section>
      <section className={styles.section} aria-label="Eligibility">
        <h2 className={styles.sectionTitle}>Eligibility</h2>
        <ul className={styles.list}>
          {eligibility.data.requirements.map((row) => {
            const available = requirementIsAvailable(row, eligibility.data!, now);
            return (
              <li key={row.key} className={styles.row}>
                <span className={styles.rowMain}>
                  <span className={styles.rowTitle}>{row.label}</span>
                  <span className={styles.rowMeta}>{available ? `${row.currentValue.toLocaleString()} / ${row.requiredValue.toLocaleString()}${row.remaining > 0 ? ` · ${row.remaining.toLocaleString()} to go` : ""}` : `Target: ${row.requiredValue.toLocaleString()} · Current data unavailable`}</span>
                  {available && row.requiredValue > 0 ? <progress aria-label={row.label} max={row.requiredValue} value={Math.min(row.currentValue, row.requiredValue)} /> : null}
                  {available && row.dataAsOf ? <span className={styles.rowMeta}>Updated {new Date(row.dataAsOf).toLocaleString()}</span> : null}
                </span>
                <span className={styles.rowMeta}>{available ? row.met ? "Met" : "Not met" : "Unavailable"}</span>
              </li>
            );
          })}
        </ul>
        <p className={styles.note} role="status">{decision === "unavailable" ? "Current trusted analytics or moderation data is unavailable. Eligibility cannot be confirmed." : decision === "manual_review" ? "You qualify to apply. Your application will require review." : decision === "auto_approve" ? "You meet the requirements. The server determines approval when you apply." : "You have not met the application requirements yet."}</p>
        {decision !== "unavailable" ? <p className={styles.note}>{eligibility.data.decisionNote}</p> : null}
      </section>
      {status ? (
        <p className={styles.note}>Application status: {status}{application.data?.rejectionReason ? ` — ${application.data.rejectionReason}` : ""}</p>
      ) : null}
      {rules.data ? (
        <div className={styles.card}>
          <span className={styles.rowTitle}>Revenue share</span>
          <span className={styles.rowMeta}>Gifts up to {rules.data.giftCreatorSharePercentUpTo}% · Ads {rules.data.adsRevenueCreatorSharePercent}% · {rules.data.withdrawalFeeDescription}</span>
        </div>
      ) : null}
      <div className={styles.links}>
        {status === "approved" ? (
          <Link className={styles.primary} href="/creator">Open creator dashboard</Link>
        ) : status === "pending" ? (
          <span className={styles.note}>Your application is under review.</span>
        ) : !reapplyAvailable ? (
          <p className={styles.note}>You can apply again after {new Date(application.data!.reapplyAvailableAt!).toLocaleString()}.</p>
        ) : decision === "auto_approve" || decision === "manual_review" ? (
          <Link className={styles.primary} href="/creator/apply">Apply now</Link>
        ) : (
          <p className={styles.note}>{decision === "unavailable" ? "Applications are paused until trusted eligibility and moderation data is available." : "You can apply once the eligibility requirements are met."}</p>
        )}
      </div>
    </div>
  );
}
