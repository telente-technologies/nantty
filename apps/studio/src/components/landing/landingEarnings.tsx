import { LandingIcon, type LandingIconName } from "./landingIcons";
import shared from "./landingPage.module.css";
import styles from "./landingEarnings.module.css";
import { PrelaunchLoginAction } from "./prelaunchLoginAction";

const earningStreams: readonly { title: string; figure: string; description: string; icon: LandingIconName }[] = [
  { title: "Live coin donations", figure: "Choose an amount", description: "Viewers can support a conversation with a direct coin donation. There are no live gift catalogs, battles or game contributions.", icon: "coins" },
  { title: "Fan subscriptions", figure: "You keep 80%", description: "Fans subscribe monthly for badges and perks you choose. You keep 80% of each subscription after app store fees.", icon: "star" },
  { title: "Ad revenue share", figure: "For eligible content", description: "Eligible replays, clips and the comment sections under your posts earn a share of ad revenue. Live ads only run if you turn them on. Nantty shares revenue; it does not pay per view.", icon: "megaphone" },
];

const payoutFacts = ["Complete identity and payout checks before withdrawing", "Review the applicable fees before confirming", "Processing time depends on the payout provider", "Some withdrawals may require an additional safety review"];

export function LandingEarnings() {
  return (
    <section id="earnings" className={`${shared.section} ${styles.section}`} aria-labelledby="earnings-heading">
      <div className={shared.inner}>
        <div className={styles.intro}>
          <p className={styles.eyebrow}>Earnings</p>
          <h2 id="earnings-heading" className={styles.heading}>
            Build with <span className={styles.accent}>your community.</span>
          </h2>
          <p className={styles.lede}>See creator earnings and eligible payouts in one workspace. Live coin donations are separate from ad revenue share and subscriptions.</p>
        </div>
        <div className={styles.layout}>
          <ul className={styles.streams}>
            {earningStreams.map((stream) => (
              <li key={stream.title} className={styles.streamCard}>
                <span className={styles.streamIcon}>
                  <LandingIcon name={stream.icon} size={22} />
                </span>
                <h3 className={styles.streamTitle}>{stream.title}</h3>
                <p className={styles.streamFigure}>{stream.figure}</p>
                <p className={styles.streamDescription}>{stream.description}</p>
              </li>
            ))}
          </ul>
          <article className={styles.payoutCard} aria-labelledby="payout-heading">
            <p className={styles.payoutLabel}>Creator wallet</p>
            <p className={styles.payoutBalance}>Your verified balance</p>
            <div className={styles.bankRow}>
              <span className={styles.bankIcon}>
                <LandingIcon name="bank" size={20} />
              </span>
              <span className={styles.bankText}>
                <strong>Your bank account</strong>
                <span>Verified payout setup</span>
              </span>
              <span className={styles.verifiedChip}>
                <LandingIcon name="check" size={12} strokeWidth={3} />
                Verified
              </span>
            </div>
            <h3 id="payout-heading" className={styles.payoutHeading}>
              Payouts to your bank
            </h3>
            <ul className={styles.payoutFacts}>
              {payoutFacts.map((fact) => (
                <li key={fact}>
                  <LandingIcon name="check" size={16} strokeWidth={2.6} className={styles.factIcon} />
                  {fact}
                </li>
              ))}
            </ul>
            <PrelaunchLoginAction className={shared.primaryAction}>
              Go live with Studio
            </PrelaunchLoginAction>
          </article>
        </div>
      </div>
    </section>
  );
}
