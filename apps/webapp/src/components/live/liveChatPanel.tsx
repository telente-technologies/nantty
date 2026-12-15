"use client";

import { MentionText } from "@/components/mentions/mentionText";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState, type FormEvent } from "react";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import { SignInRequiredState } from "@/components/auth/signInRequiredState";
import { useSession } from "@/components/providers/sessionProvider";
import { useCommentCooldown } from "@/components/live/useCommentCooldown.hook";
import { Avatar } from "@/components/ui/media";
import { showToast } from "@/components/ui/toast";
import { readErrorMessageForDisplay } from "@/services/clientApi.service";
import { liveService } from "@/services/webActions.service";
import { useAuthStore } from "@/store/auth.store";
import { canReplayLiveComment, createPendingLiveComment, readCommentCooldownDeadline, readCommentRetryDeadline } from "@/utils/liveCommentCooldown.util";

import panelStyles from "./livePanels.module.css";

type PendingComment = { readonly text: string; readonly queuedAt: number };
const pendingCommentKey = (liveId: string, userId: string) => ["live", liveId, "pending-comment", userId] as const;

export function LiveChatPanel({ liveId, isRealtime = false, ended = false }: { readonly liveId: string; readonly isRealtime?: boolean; readonly ended?: boolean }) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState("");
  const { viewer } = useSession();
  const cooldown = useCommentCooldown(liveId, viewer?.id ?? null);
  const pendingComment = useQuery<PendingComment | null>({ queryKey: pendingCommentKey(liveId, viewer?.id ?? ""), queryFn: async () => null, enabled: false });
  const commentsQuery = useQuery({ queryKey: ["live", liveId, "comments"], queryFn: () => liveService.fetchLiveComments(liveId), refetchInterval: isRealtime ? 30_000 : 5_000, retry: false, enabled: viewer !== null });
  const sendMutation = useMutation({
    mutationFn: (text: string) => liveService.postLiveComment(liveId, text),
    onSuccess: (comment, text) => {
      setDraft((current) => current.trim() === text ? "" : current);
      cooldown.setDeadline(readCommentCooldownDeadline(comment.nextCommentAt));
      void queryClient.invalidateQueries({ queryKey: ["live", liveId, "comments"] });
    },
    onError: (error) => {
      const deadline = readCommentRetryDeadline(error);
      if (deadline !== null) {
        cooldown.setDeadline(deadline);
        return;
      }
      showToast({ text: readErrorMessageForDisplay(error), tone: "error" });
    },
  });
  const { mutate } = sendMutation;
  useEffect(() => {
    if (!viewer || !cooldown.ready || !pendingComment.data) return;
    const pending = pendingComment.data;
    const key = pendingCommentKey(liveId, viewer.id);
    const timer = window.setTimeout(() => {
      if (queryClient.getQueryData(key) !== pending) return;
      queryClient.setQueryData(key, null);
      setDraft(pending.text);
      if (canReplayLiveComment(pending.queuedAt, cooldown.deadline, ended)) mutate(pending.text);
    }, 0);
    return () => window.clearTimeout(timer);
  }, [viewer, cooldown.ready, cooldown.deadline, pendingComment.data, liveId, ended, mutate, queryClient]);

  function submitDraft(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = draft.trim();
    if (!text || ended || sendMutation.isPending) return;
    if (!viewer) {
      const path = window.location.pathname;
      const pending = createPendingLiveComment(text);
      requireAuthThen(() => {
        const user = useAuthStore.getState().user;
        if (user && window.location.pathname === path) queryClient.setQueryData(pendingCommentKey(liveId, user.id), pending);
      }, "Sign in to chat in this live.");
      return;
    }
    if (cooldown.ready && (cooldown.deadline === null || cooldown.deadline <= Date.now())) sendMutation.mutate(text);
  }

  return (
    <section className={panelStyles.chat} aria-labelledby="live-chat-title">
      <h2 id="live-chat-title" className={panelStyles.sectionTitle}>
        Live chat
      </h2>
      {viewer === null ? <SignInRequiredState title="Sign in to see the chat" description="Sign in or create a free account to read and join the live chat." /> : null}
      <ol className={panelStyles.chatList} aria-live="polite">
        {(commentsQuery.data?.data ?? []).filter((comment) => comment.kind !== "gift").map((comment) => (
          <li key={comment.id} className={[panelStyles.chatRow, comment.kind === "gift" ? panelStyles.chatRowGift : ""].join(" ")}>
            <Avatar name={comment.author.name} src={comment.author.avatarUrl} size="xs" />
            <p>
              <strong>{comment.author.name}</strong> {comment.kind === "joined" ? "joined" : comment.gift ? `sent ${comment.gift.quantity} × ${comment.gift.emoji} ${comment.gift.name}` : <MentionText text={comment.text} />}
            </p>
          </li>
        ))}
      </ol>
      {!ended ? <form className={panelStyles.chatComposer} onSubmit={submitDraft}>
        <label htmlFor="live-chat-input" className="visuallyHidden">
          Say something
        </label>
        <input id="live-chat-input" className={panelStyles.chatInput} value={draft} maxLength={200} placeholder="Say something…" onChange={(event) => setDraft(event.target.value)} />
        <button type="submit" className={panelStyles.chatSend} disabled={!draft.trim() || sendMutation.isPending || (!!viewer && (!cooldown.ready || !!pendingComment.data)) || cooldown.seconds > 0} aria-live="polite">
          {cooldown.seconds > 0 ? `${cooldown.seconds}s` : "Send"}
        </button>
      </form> : ended ? <p>Chat is closed because this live has ended.</p> : null}
    </section>
  );
}
