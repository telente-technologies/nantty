"use client";

import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { ModalDialog } from "@/components/ui/modalDialog";
import { showToast } from "@/components/ui/toast";
import { readErrorMessageForDisplay } from "@/services/clientApi.service";
import { reportsService, type ReportTargetType } from "@/services/webActions.service";
import { CopyrightClaimDialog } from "@/components/copyright/copyrightClaimDialog";

import styles from "./actionDialogs.module.css";

const reportReasons = [
  { value: "spam", label: "Spam or misleading" },
  { value: "scam", label: "Scam or fraud" },
  { value: "prohibited_items", label: "Counterfeit or fake product" },
  { value: "harassment", label: "Harassment or bullying" },
  { value: "hate", label: "Hate speech or symbols" },
  { value: "sexual_content", label: "Nudity or sexual content" },
  { value: "violence", label: "Violence or dangerous acts" },
  { value: "intellectual_property", label: "Copyright or trademark" },
  { value: "other", label: "Something else" },
] as const;

const targetNames: Record<ReportTargetType, string> = { post: "post", clip: "clip", comment: "comment", live: "live", space: "Space", user: "account", product: "product", store: "store", sound: "sound", message: "message" };
const maxReportDetailsLength = 500;

interface ReportDialogProps {
  readonly isOpen: boolean;
  readonly onClose: () => void;
  readonly targetType: ReportTargetType;
  readonly targetId: string;
  readonly onSubmitted?: (reason: string) => void;
  readonly initialReason?: string;
}

const copyrightClaimTargets = new Set<ReportTargetType>(["post", "clip", "live"]);

export function ReportDialog({ isOpen, onClose, targetType, targetId, onSubmitted, initialReason }: ReportDialogProps) {
  const [reason, setReason] = useState<string>(initialReason ?? "");
  const [isClaimOpen, setIsClaimOpen] = useState(false);
  const routesToCopyrightClaim = reason === "intellectual_property" && copyrightClaimTargets.has(targetType);
  const [details, setDetails] = useState("");
  const [confirmSubmit, setConfirmSubmit] = useState(false);
  const reportMutation = useMutation({
    mutationFn: () => reportsService.submitReport(targetType, targetId, reason, details.trim()),
    onSuccess: () => {
      onSubmitted?.(reason);
      showToast({ text: "Report sent. Thanks for helping keep Nantty safe." });
      closeDialog();
    },
  });

  function closeDialog() {
    setReason("");
    setDetails("");
    setIsClaimOpen(false);
    setConfirmSubmit(false);
    reportMutation.reset();
    onClose();
  }

  if (isClaimOpen) {
    return <CopyrightClaimDialog isOpen={isOpen} onClose={closeDialog} targetType={targetType as "post" | "clip" | "live"} targetId={targetId} />;
  }

  return (
    <ModalDialog
      isOpen={isOpen}
      onClose={closeDialog}
      title={confirmSubmit ? "Submit this report?" : `Report this ${targetNames[targetType]}`}
      description={confirmSubmit ? `Our safety team will review your report about this ${targetNames[targetType]}. The person won't be told who sent it.` : "Reports are anonymous. The person you report won't know it was you."}
      intent="report"
      footer={
        <>
          {confirmSubmit ? <>
            <Button variant="secondary" onClick={() => setConfirmSubmit(false)}>Go back</Button>
            <Button variant="danger" busy={reportMutation.isPending} onClick={() => reportMutation.mutate()}>Submit report</Button>
          </> : <>
            <Button variant="secondary" onClick={closeDialog}>Cancel</Button>
            {routesToCopyrightClaim ? <Button onClick={() => setIsClaimOpen(true)}>Continue to copyright claim</Button> : <Button onClick={() => setConfirmSubmit(true)} disabled={!reason}>Review report</Button>}
          </>}
        </>
      }
    >
      {confirmSubmit ? <p>Please confirm that you want to submit this report. Moderators will review the selected reason and details.</p> : <>
      <fieldset className={styles.optionList}>
        <legend className="visuallyHidden">Why are you reporting this?</legend>
        {reportReasons.map((option) => (
          <label key={option.value} className={styles.option}>
            <input type="radio" name="report-reason" value={option.value} checked={reason === option.value} onChange={() => setReason(option.value)} />
            <span className={styles.optionTitle}>{option.label}</span>
          </label>
        ))}
      </fieldset>
      <label className={styles.label} htmlFor="report-details">
        Anything else we should know? (optional)
      </label>
      <textarea id="report-details" className={styles.textarea} maxLength={maxReportDetailsLength} aria-describedby="report-details-count" value={details} onChange={(event) => setDetails(event.target.value)} />
      <p id="report-details-count" className={styles.muted} aria-live="polite">{details.length}/{maxReportDetailsLength}</p>
      </>}
      {reportMutation.isError ? (
        <p className={styles.error} role="alert">
          {readErrorMessageForDisplay(reportMutation.error)}
        </p>
      ) : null}
    </ModalDialog>
  );
}
