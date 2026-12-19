"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { StageConversation } from "@/components/live/stageConversation";
import { liveSafetyService } from "@/services/liveSafety.service";
import type { GuestReportReason, ID, StageGuest } from "@/types";

import styles from "./liveSafety.module.css";

const GUEST_REPORT_REASONS: readonly { readonly value: GuestReportReason; readonly label: string }[] = [
  { value: "child_safety", label: "Child safety (urgent)" },
  { value: "self_harm", label: "Self-harm or suicide (urgent)" },
  { value: "violence", label: "Violence or dangerous acts (urgent)" },
  { value: "sexual_content", label: "Nudity or sexual content" },
  { value: "hate", label: "Hate" },
  { value: "harassment", label: "Harassment or bullying" },
  { value: "scam", label: "Scam or fraud" },
  { value: "intellectual_property", label: "Copyright or intellectual property" },
  { value: "other", label: "Something else" },
];

function GuestReportForm({ liveId, guest, onDone }: { readonly liveId: ID; readonly guest: StageGuest; readonly onDone: () => void }) {
  const [reason, setReason] = useState<GuestReportReason | "">("");
  const [details, setDetails] = useState("");
  const report = useMutation({ mutationFn: () => liveSafetyService.reportGuest(liveId, guest.user.id, reason as GuestReportReason, details.trim()) });
  if (report.isSuccess) {
    return (
      <p className={styles.muted}>
        Report sent. Our safety team will review @{guest.user.username}. You can also remove them from the stage.{" "}
        <button type="button" className={styles.linkButton} onClick={onDone}>
          Close
        </button>
      </p>
    );
  }
  return (
    <form
      className={styles.reportForm}
      onSubmit={(event) => {
        event.preventDefault();
        if (reason) report.mutate();
      }}
    >
      <label className={styles.muted} htmlFor={`guest-reason-${guest.slotId}`}>
        Why are you reporting @{guest.user.username}?
      </label>
      <select id={`guest-reason-${guest.slotId}`} className={styles.select} value={reason} onChange={(event) => setReason(event.target.value as GuestReportReason)}>
        <option value="">Choose a reason</option>
        {GUEST_REPORT_REASONS.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      {reason === "self_harm" ? (
        <p className={styles.notice}>If someone is in immediate danger, contact local emergency services now. Free helplines are listed at findahelpline.com.</p>
      ) : null}
      <textarea className={styles.textarea} aria-label="Details (optional)" placeholder="Details (optional)" maxLength={400} value={details} onChange={(event) => setDetails(event.target.value)} />
      {report.isError ? <p className={styles.error}>{report.error instanceof Error ? report.error.message : "Couldn't send the report."}</p> : null}
      <div className={styles.formActions}>
        <Button type="button" variant="secondary" size="sm" onClick={onDone}>
          Cancel
        </Button>
        <Button type="submit" variant="danger" size="sm" disabled={!reason} busy={report.isPending}>
          Send report
        </Button>
      </div>
    </form>
  );
}

export function StageGuestsPanel({ liveId, isActive, isRealtime = false }: { readonly liveId: ID; readonly isActive: boolean; readonly isRealtime?: boolean }) {
  const queryClient = useQueryClient();
  const guests = useQuery({ queryKey: ["live-stage-guests", liveId], queryFn: () => liveSafetyService.fetchStage(liveId), enabled: isActive, refetchInterval: isRealtime ? 30_000 : 10_000 });
  const [reportingSlotId, setReportingSlotId] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [role, setRole] = useState<"speaker" | "cohost">("speaker");
  const isHost = guests.data?.myRole === "host";
  const viewers = useQuery({ queryKey: ["live-stage-viewers", liveId, search.trim()], queryFn: () => liveSafetyService.searchViewers(liveId, search.trim()), enabled: isActive && isHost, refetchInterval: 10_000 });
  const action = useMutation({
    mutationFn: (operation: () => Promise<unknown>) => operation(),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["live-stage-guests", liveId] });
      void queryClient.invalidateQueries({ queryKey: ["live-stage-viewers", liveId] });
    },
  });
  if (!isActive) return null;
  const stage = guests.data;
  const streamers = stage?.streamers.filter((streamer) => streamer.role === "guest") ?? [];
  const full = stage ? stage.streamers.length + stage.invitations.filter((invite) => invite.state === "invited").length >= 10 : false;
  return (
    <section className={styles.card}>
      <h2 className={styles.cardTitle}>Guests on stage</h2>
      {guests.isPending ? <p className={styles.muted} role="status">Loading stage guests…</p> : null}
      {guests.isError ? <p className={styles.error} role="alert">Stage guests could not be loaded. <button type="button" className={styles.linkButton} onClick={() => void guests.refetch()}>Retry</button></p> : null}
      {action.isError ? <p className={styles.error} role="alert">{action.error instanceof Error ? action.error.message : "Couldn't update the stage."}</p> : null}
      {guests.isSuccess && streamers.length === 0 ? <p className={styles.muted}>No guests on stage right now.</p> : null}
      <ul className={styles.guestList}>
        {streamers.map((guest) => (
          <li key={guest.slotId} className={styles.guestItem}>
            <div className={styles.guestRow}>
              <span>
                <strong>{guest.user.name || guest.user.username}</strong> <span className={styles.muted}>@{guest.user.username}</span>
              </span>
              {isHost ? <div className={styles.formActions}>
                <Button variant="secondary" size="sm" disabled={action.isPending} onClick={() => action.mutate(() => liveSafetyService.muteGuest(liveId, guest.user.id, !guest.audioMutedByHost))}>{guest.audioMutedByHost ? "Allow mic" : "Mute mic"}</Button>
                <Button variant="danger" size="sm" disabled={action.isPending} onClick={() => { if (window.confirm(`Remove ${guest.user.name || guest.user.username} from the stage?`)) action.mutate(() => liveSafetyService.removeGuest(liveId, guest.user.id)); }}>Remove</Button>
              </div> : null}
              {reportingSlotId === guest.slotId ? null : (
                <Button variant="secondary" size="sm" onClick={() => setReportingSlotId(guest.slotId)}>
                  Report guest
                </Button>
              )}
            </div>
            {reportingSlotId === guest.slotId ? <GuestReportForm liveId={liveId} guest={guest} onDone={() => setReportingSlotId(null)} /> : null}
          </li>
        ))}
      </ul>
      {isHost && stage ? <>
        <StageConversation liveId={liveId} guests={stage.streamers} />
        <h3 className={styles.cardTitle}>Requests to join</h3>
        {stage.joinRequests.length === 0 ? <p className={styles.muted}>No pending requests.</p> : null}
        {stage.joinRequests.map((request) => <div className={styles.guestRow} key={request.id}>
          <span>{request.user.name || request.user.username} <span className={styles.muted}>@{request.user.username}</span></span>
          <div className={styles.formActions}>
            <Button variant="secondary" size="sm" disabled={action.isPending} onClick={() => action.mutate(() => liveSafetyService.decideRequest(liveId, request.id, "decline"))}>Decline</Button>
            <Button size="sm" disabled={action.isPending || full} onClick={() => action.mutate(() => liveSafetyService.decideRequest(liveId, request.id, "approve"))}>Approve</Button>
          </div>
        </div>)}
        <h3 className={styles.cardTitle}>Invite viewers</h3>
        <label className={styles.muted} htmlFor="stage-viewer-search">Search viewers</label>
        <input id="stage-viewer-search" className={styles.select} value={search} onChange={(event) => setSearch(event.target.value)} />
        <label className={styles.muted} htmlFor="stage-invite-role">Invite as</label>
        <select id="stage-invite-role" className={styles.select} value={role} onChange={(event) => setRole(event.target.value as "speaker" | "cohost")}>
          <option value="speaker">Speaker</option><option value="cohost">Co-host</option>
        </select>
        {full ? <p className={styles.muted}>The stage is full.</p> : null}
        {viewers.isPending ? <p className={styles.muted} role="status">Loading viewers…</p> : null}
        {viewers.isError ? <p className={styles.error} role="alert">Viewers could not be loaded. <button type="button" className={styles.linkButton} onClick={() => void viewers.refetch()}>Retry</button></p> : null}
        {viewers.isSuccess && viewers.data.length === 0 ? <p className={styles.muted}>No viewers found.</p> : null}
        {viewers.data?.map((viewer) => {
          const invited = stage.invitations.some((invite) => invite.user.id === viewer.id && invite.state === "invited");
          const onStage = stage.streamers.some((streamer) => streamer.user.id === viewer.id);
          return <div className={styles.guestRow} key={viewer.id}>
            <span>{viewer.name || viewer.username} <span className={styles.muted}>@{viewer.username}</span></span>
            <Button size="sm" disabled={action.isPending || full || invited || onStage} onClick={() => action.mutate(() => liveSafetyService.inviteGuest(liveId, viewer.id, role))}>{onStage ? "On stage" : invited ? "Invited" : "Invite"}</Button>
          </div>;
        })}
      </> : null}
    </section>
  );
}
