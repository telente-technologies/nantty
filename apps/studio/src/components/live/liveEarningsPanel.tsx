import type { LiveAnalyticsSummaryWire, LiveEarnings } from "@/types";
import { formatCountWithThousandsSuffix } from "@/utils/formatDate.util";

import styles from "./liveEarningsPanel.module.css";

interface LiveEarningsPanelProps {
  readonly earnings: LiveEarnings;
  readonly viewers: number;
  readonly peakViewers: number;
  readonly analytics?: LiveAnalyticsSummaryWire;
}

export function LiveEarningsPanel({ earnings, viewers, peakViewers, analytics }: LiveEarningsPanelProps) {
  const duration = analytics ? formatDuration(analytics.durationSeconds) : null;
  const metrics = [
    { label: "Coins donated", value: formatCountWithThousandsSuffix(earnings.coins) },
    { label: "Your coin share", value: formatCountWithThousandsSuffix(earnings.creatorCoins) },
    { label: "Donation events", value: formatCountWithThousandsSuffix(earnings.donationCount) },
    ...(analytics ? [
      { label: "Unique viewers", value: formatCountWithThousandsSuffix(analytics.uniqueViewers) },
      { label: "Peak viewers", value: formatCountWithThousandsSuffix(analytics.peakViewers) },
      { label: "Comments", value: formatCountWithThousandsSuffix(analytics.comments) },
      { label: "New followers", value: analytics.newFollowers === null ? "Unavailable" : formatCountWithThousandsSuffix(analytics.newFollowers) },
      { label: "Duration", value: duration ?? "Unavailable" },
    ] : [
      { label: "Watching now", value: formatCountWithThousandsSuffix(viewers) },
      { label: "Peak viewers", value: formatCountWithThousandsSuffix(peakViewers) },
    ]),
  ];

  return (
    <section className={styles.panel} aria-label="Live audience and coin totals">
      <h2 className={styles.heading}>{analytics ? "Live recap" : "Live audience and coin totals"}</h2>
      <ul className={styles.metrics}>
        {metrics.map((metric) => (
          <li key={metric.label} className={styles.metric}>
            <span className={styles.metricLabel}>{metric.label}</span>
            <span className={styles.metricValue}>{metric.value}</span>
          </li>
        ))}
      </ul>
      {analytics ? <p className={styles.muted}>Donation totals are shown in coins, not cash. Eligible creator earnings and payout status are available in your wallet.</p> : null}
    </section>
  );
}

function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainder = seconds % 60;
  return hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m ${remainder}s`;
}
