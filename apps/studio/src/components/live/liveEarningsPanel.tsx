import type { LiveAnalyticsSummaryWire, LiveEarnings } from "@/types";
import { formatCountWithThousandsSuffix } from "@/utils/formatDate.util";

import styles from "./liveEarningsPanel.module.css";

interface LiveEarningsPanelProps {
  readonly earnings: LiveEarnings | null;
  readonly viewers: number;
  readonly peakViewers: number;
  readonly analytics?: LiveAnalyticsSummaryWire;
  readonly ended?: boolean;
  readonly loading?: boolean;
}

type Metric = { readonly label: string; readonly value: string };
const count = formatCountWithThousandsSuffix;

function Metrics({ items }: { readonly items: readonly Metric[] }) {
  return <ul className={styles.metrics}>{items.map(({ label, value }) => <li key={label} className={styles.metric}><span className={styles.metricLabel}>{label}</span><span className={styles.metricValue}>{value}</span></li>)}</ul>;
}

export function LiveEarningsPanel({ earnings, viewers, peakViewers, analytics, ended = false, loading = false }: LiveEarningsPanelProps) {
  if (ended && !analytics) return <section className={styles.panel} aria-label="Live recap"><h2 className={styles.heading}>Live recap</h2>{loading ? <p role="status">Loading analytics…</p> : null}</section>;
  if (!analytics) return <section className={styles.panel} aria-label="Live audience and coin totals"><h2 className={styles.heading}>Live audience and coin totals</h2><Metrics items={[{ label: "Watching now", value: count(viewers) }, { label: "Peak viewers", value: count(peakViewers) }, { label: "Coins donated", value: earnings ? count(earnings.coins) : "Unavailable" }, { label: "Your coin share", value: earnings ? count(earnings.creatorCoins) : "Unavailable" }, { label: "Donations", value: earnings ? count(earnings.donationCount) : "Unavailable" }]} /></section>;

  const sections: { title: string; items: Metric[] }[] = [
    { title: "Audience", items: [{ label: "Peak viewers", value: count(analytics.peakViewers) }, { label: "Watch time", value: formatDuration(analytics.totalWatchSeconds) }, { label: "Average watch time", value: formatDuration(analytics.averageWatchSeconds) }, { label: "Stage guests", value: count(analytics.stageGuests) }] },
    { title: "Engagement", items: [{ label: "Comments", value: count(analytics.comments) }, { label: "People who commented", value: count(analytics.uniqueCommenters) }, { label: "Products added", value: count(analytics.productsAdded) }] },
    { title: "Revenue", items: [{ label: "Coins donated", value: earnings ? count(earnings.coins) : "Unavailable" }, { label: "Your coin share", value: earnings ? count(earnings.creatorCoins) : "Unavailable" }, { label: "Donors", value: earnings ? count(earnings.donorCount) : "Unavailable" }, { label: "Donations", value: earnings ? count(earnings.donationCount) : "Unavailable" }] },
    { title: "Growth", items: [{ label: "New followers during live", value: analytics.newFollowers === null ? "Unavailable" : count(analytics.newFollowers) }] },
  ];
  return (
    <section className={styles.panel} aria-label="Live recap">
      <h2 className={styles.heading}>Live recap</h2>
      <div className={styles.hero}><Metrics items={[{ label: "Unique viewers", value: count(analytics.uniqueViewers) }, { label: "Duration", value: formatDuration(analytics.durationSeconds) }, { label: "Your coin share", value: earnings ? count(earnings.creatorCoins) : "Unavailable" }]} /></div>
      <div className={styles.columns}>{sections.map((section) => <section key={section.title}><h3 className={styles.sectionHeading}>{section.title}</h3><Metrics items={section.items} /></section>)}</div>
      <section aria-label="Top donors">
        <h3 className={styles.sectionHeading}>Top donors</h3>
        {!earnings ? <p className={styles.muted}>Donation totals are unavailable.</p> : earnings.topDonors.length === 0 ? <p className={styles.muted}>No coin donations during this live.</p> : (
          <ol className={styles.list}>
            {earnings.topDonors.map((donor) => <li key={donor.userId} className={styles.row}><span>{donor.name || (donor.username ? `@${donor.username}` : "Supporter")}</span><span className={styles.rowValue}>{count(donor.coins)} coins</span></li>)}
          </ol>
        )}
      </section>
      <p className={styles.muted}>Comments exclude removed messages. Products added includes products selected before the live.</p>
      <p className={styles.muted}>Donation totals are shown in coins, not cash. Eligible creator earnings and payout status are available in your wallet.</p>
    </section>
  );
}

function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainder = seconds % 60;
  return hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m ${remainder}s`;
}
