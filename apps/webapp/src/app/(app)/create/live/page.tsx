"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { OfficialStoreBadges } from "@nantty/web-kit";

import { SignInRequiredState } from "@/components/auth/signInRequiredState";
import styles from "@/components/create/composer.module.css";
import { CreateModeTabs } from "@/components/create/createModeTabs";
import { useSession } from "@/components/providers/sessionProvider";
import { Spinner } from "@/components/ui/feedback";
import { storeLinks } from "@/config/brandContact.config";
import { composerService } from "@/services/composer.service";

export default function GoLivePage() {
  const { viewer } = useSession();
  const creatorStatus = useQuery({ queryKey: ["creator", "status", viewer?.id ?? ""], queryFn: composerService.fetchMyCreatorStatus, enabled: viewer !== null, retry: false });
  if (!viewer) return <SignInRequiredState title="Sign in to go live" description="Sign in to create posts, clips and lives." />;
  const canHostLive = creatorStatus.data?.status === "approved" && creatorStatus.data.canGoLive === true;
  return (
    <>
      <CreateModeTabs active="live" />
      <section className={styles.liveGate} aria-labelledby="go-live-title">
        <h1 id="go-live-title" className={styles.title}>Go live</h1>
        {creatorStatus.isLoading ? <Spinner label="Checking your creator status" /> : creatorStatus.isError ? (
          <>
            <p role="alert">We couldn't confirm your Creator Program access. Please try again.</p>
            <button type="button" className={styles.textButton} onClick={() => void creatorStatus.refetch()}>Try again</button>
          </>
        ) : canHostLive ? (
          <>
            <p>You’re approved to host. Start your live from the Nantty mobile app; desktop viewers can watch, chat and donate coins.</p>
            <p className={styles.hint}>Your followers can watch, chat and donate coins from the web once you&apos;re live.</p>
            <OfficialStoreBadges links={storeLinks} />
            <Link href="/live" className={styles.textButton}>See who&apos;s live now</Link>
          </>
        ) : (
          <>
            <p>Only approved Creator Program members can host live conversations. A seller account by itself does not include live-host access.</p>
            <p className={styles.hint}>Meet the Creator Program eligibility requirements, apply, and wait for approval before hosting. Qualifying metrics do not automatically approve an application.</p>
            <Link href="/creator/program" className={styles.textButton}>Learn about the Creator Program</Link>
          </>
        )}
      </section>
    </>
  );
}
