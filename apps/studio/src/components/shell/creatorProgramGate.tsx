"use client";

import { useQuery } from "@tanstack/react-query";

import { ErrorState, Skeleton } from "@/components/ui/feedback";
import { Card, DataRows, Muted, PageHeader, pageStyles } from "@/components/ui/studioPage";
import { webappLinks } from "@/config/webappLinks.config";
import { creatorService } from "@/services/creator.service";

const shortDate = (iso: string) => new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });

function ApplicationState() {
  const application = useQuery({ queryKey: ["creator", "application"], queryFn: creatorService.fetchMyApplication });
  const data = application.data;
  if (!data) return null;
  if (data.status === "pending") return <Muted>{`Your application from ${shortDate(data.submittedAt)} is in review. We'll email you when it's decided.`}</Muted>;
  if (data.status === "rejected") {
    const reapply = data.reapplyAvailableAt ? ` You can apply again from ${shortDate(data.reapplyAvailableAt)}.` : "";
    return <p className={pageStyles.error}>{`Your last application wasn't approved${data.rejectionReason ? `: ${data.rejectionReason}` : "."}${reapply}`}</p>;
  }
  return null;
}

export function CreatorProgramGate() {
  const eligibility = useQuery({ queryKey: ["creator", "eligibility"], queryFn: creatorService.fetchEligibility });
  return (
    <div className={pageStyles.page}>
      <PageHeader title="Studio is for Creator Program members" subtitle="Approved creators can host lives, receive eligible coin donations, sell subscriptions and manage creator earnings. Here's how close you are." />
      <ApplicationState />
      <Card title="Your requirements">
        {eligibility.isError ? <ErrorState title="Requirements didn't load" error={eligibility.error} onRetry={() => void eligibility.refetch()} /> : null}
        {eligibility.isLoading ? <Skeleton height={120} /> : null}
        {eligibility.data ? (
          <>
            <DataRows rows={eligibility.data.requirements.map((requirement) => ({ key: requirement.key, label: requirement.label, detail: requirement.met ? "Met" : requirement.available ? `${requirement.remaining.toLocaleString()} to go` : "Data unavailable", value: requirement.available ? `${requirement.currentValue.toLocaleString()} / ${requirement.requiredValue.toLocaleString()}` : "Pending trusted source" }))} />
            <Muted>{eligibility.data.decisionNote}</Muted>
            <Muted>{eligibility.data.metricsAvailable && eligibility.data.standingAvailable ? `Creator metrics last updated ${shortDate(eligibility.data.metricsAsOf ?? "")}; source: ${eligibility.data.metricsSource ?? "trusted analytics"}.` : "Trusted analytics or moderation has not supplied a current snapshot. Eligibility stays unavailable until both trusted sources report."}</Muted>
            {eligibility.data.eligible ? <a href={webappLinks.creatorApply} className={pageStyles.textLink}>Apply to the Creator Program</a> : <a href={webappLinks.creatorProgram} className={pageStyles.textLink}>How to qualify</a>}
          </>
        ) : null}
      </Card>
    </div>
  );
}
