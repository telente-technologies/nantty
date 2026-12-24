"use client";

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import type { useLiveStage } from "@/components/live/liveStage.hook";
import styles from "@/components/live/liveStagePanel.module.css";
import { readErrorMessageForDisplay } from "@/services/clientApi.service";
import { liveStageService } from "@/services/liveStage.service";
import { requestConfirmation } from "@/components/ui/confirmDialog";
import { confirmStageExit } from "@/utils/liveExitConfirmation.util";

export function LiveStagePanel({ liveId, userId, controller }: { readonly liveId: string; readonly userId: string | null; readonly controller: ReturnType<typeof useLiveStage> }) {
  const [search, setSearch] = useState("");
  const stage = controller.stage;
  const host = stage?.myRole === "host";
  const viewers = useQuery({ queryKey: ["live-stage-viewers", liveId, search], queryFn: () => liveStageService.viewers(liveId, search), enabled: !!host, refetchInterval: 10_000 });
  const run = controller.run;
  if (!userId) return <button type="button" onClick={() => requireAuthThen(() => undefined, "Sign in to join the stage.")}>Ask to join the stage</button>;
  if (!stage) return <p role="status">{controller.isError ? "Stage unavailable. Reconnecting…" : "Loading stage…"}</p>;
  const invitation = stage.invitationForMe?.state === "invited" ? stage.invitationForMe : null;
  return (
    <section className={styles.panel} aria-label="Live stage">
      <h2>Stage</h2>
      {controller.error ? <p role="alert">{readErrorMessageForDisplay(controller.error)}</p> : null}
      <ul>
        {stage.streamers.map((streamer) => <li key={streamer.slotId}>{streamer.user.name}{streamer.role === "host" ? " (host)" : ""}
          {host && streamer.role === "guest" ? <span className={styles.actions}>
            <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.mute(liveId, streamer.user.id, { audio: !streamer.audioMutedByHost }))}>{streamer.audioMutedByHost ? "Allow mic" : "Mute mic"}</button>
            <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.mute(liveId, streamer.user.id, { video: !streamer.videoMutedByHost }))}>{streamer.videoMutedByHost ? "Allow camera" : "Mute camera"}</button>
            <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.remove(liveId, streamer.user.id))}>Remove</button>
          </span> : null}
        </li>)}
      </ul>
      {invitation ? <div className={styles.actions}>You are invited to the stage.
        <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.respond(liveId, invitation.id, "accept"))}>Accept</button>
        <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.respond(liveId, invitation.id, "decline"))}>Decline</button>
      </div> : null}
      {controller.slot ? <button type="button" disabled={controller.isPending} onClick={() => {
        const slot = controller.slot;
        if (slot) void confirmStageExit(requestConfirmation, () => controller.leave(slot));
      }}>Leave stage</button> : !host && !invitation ? <button type="button" disabled={controller.isPending || stage.myJoinRequest?.state === "pending"} onClick={() => run(() => liveStageService.request(liveId))}>{stage.myJoinRequest?.state === "pending" ? "Request pending" : "Ask to join"}</button> : null}
      {host ? <>
        {stage.joinRequests.filter((request) => request.state === "pending").map((request) => <div key={request.id} className={styles.actions}>{request.user.name} wants to join
          <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.decide(liveId, request.id, "approve"))}>Approve</button>
          <button type="button" disabled={controller.isPending} onClick={() => run(() => liveStageService.decide(liveId, request.id, "decline"))}>Decline</button>
        </div>)}
        <label>Invite viewers <input value={search} onChange={(event) => setSearch(event.target.value)} /></label>
        {viewers.isError ? <p role="alert">Could not load viewers.</p> : null}
        {viewers.data?.map((viewer) => <div key={viewer.id} className={styles.actions}>{viewer.name}
          <button type="button" disabled={controller.isPending || stage.streamers.some((entry) => entry.user.id === viewer.id) || stage.invitations.some((entry) => entry.user.id === viewer.id && entry.state === "invited")} onClick={() => run(() => liveStageService.invite(liveId, viewer.id))}>Invite</button>
        </div>)}
      </> : null}
    </section>
  );
}
