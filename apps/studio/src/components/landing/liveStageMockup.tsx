import Image from "next/image";

import { LandingIcon } from "./landingIcons";
import baseStyles from "./liveStageMockup.module.css";
import partStyles from "./liveStageMockupParts.module.css";

const styles = { ...baseStyles, ...partStyles };

const phoneComments = [
  { name: "ada.styles", text: "Lagos traffic said hello" },
  { name: "bayo", text: "Which market is this?" },
  { name: "tolu_k", text: "I have a question for you" },
];

export function LiveStageMockup() {
  return (
    <div className={styles.stage}>
      <div className={styles.stagePanel} aria-hidden="true" />

      <figure className={styles.battleFrame}>
        <div className={styles.battleTiles}>
          <div className={styles.tile}>
            <Image src="/photos/creatorMicPortrait.webp" alt="Creator Temi singing into a studio microphone" fill loading="eager" fetchPriority="high" sizes="(max-width: 1000px) 46vw, 300px" className={styles.tilePhoto} />
            <span className={styles.tileName}>Temi</span>
          </div>
          <div className={styles.tile}>
            <Image src="/photos/talkHostStudio.webp" alt="Guest creator Tunde in headphones at his studio microphone" fill loading="eager" sizes="(max-width: 1000px) 46vw, 300px" className={styles.tilePhoto} />
            <span className={styles.tileName}>Tunde</span>
          </div>
        </div>

        <div className={styles.topBar}>
          <span className={styles.liveBadge}>
            <span className={styles.liveDot} aria-hidden="true" />
            Live
          </span>
          <span className={styles.viewerPill}>
            <LandingIcon name="eye" size={14} />
            2.4K
          </span>
        </div>
        <figcaption className={styles.goal}>
          <span className={styles.goalLabel}>
            Coin donation
          </span>
          <span className={styles.goalCount}>Choose an amount to support the live</span>
        </figcaption>
      </figure>

      <figure className={styles.phoneFrame}>
        <div className={styles.phoneScreen}>
          <Image src="/photos/irlLagosStreet.webp" alt="An IRL creator streaming from his phone on a Lagos street" fill sizes="(max-width: 1000px) 34vw, 180px" className={styles.tilePhoto} />
          <span className={`${styles.liveBadge} ${styles.phoneBadge}`}>
            <span className={styles.liveDot} aria-hidden="true" />
            Live
          </span>
          <ul className={styles.phoneComments} aria-label="Live comments">
            {phoneComments.map((comment) => (
              <li key={comment.name}>
                <strong>{comment.name}</strong> {comment.text}
              </li>
            ))}
          </ul>
        </div>
      </figure>

      <aside className={styles.earningsCard} aria-label="Live participation features">
        <p className={styles.earningsLabel}>Live together</p>
        <p className={styles.earningsTotal}>Conversation first</p>
        <p className={styles.goalCount}>Join the stage, follow the comments, and support with an optional coin donation.</p>
      </aside>
    </div>
  );
}
