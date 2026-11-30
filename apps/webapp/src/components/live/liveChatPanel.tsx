"use client";

import { MentionText } from "@/components/mentions/mentionText";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState, type FormEvent } from "react";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import { SignInRequiredState } from "@/components/auth/signInRequiredState";
import { useSession } from "@/components/providers/sessionProvider";
import { Avatar } from "@/components/ui/media";
import { showToast } from "@/components/ui/toast";
import { WebappRequestError, readErrorMessageForDisplay } from "@/services/clientApi.service";
import { liveService } from "@/services/webActions.service";

import panelStyles from "./livePanels.module.css";

export function LiveChatPanel({ liveId, isRealtime = false }: { readonly liveId: string; readonly isRealtime?: boolean }) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState("");
  const [nextCommentAt, setNextCommentAt] = useState<string | null>(null);
  const [now, setNow] = useState(Date.now());
  const { viewer } = useSession();
  useEffect(() => {
    setDraft("");
    setNextCommentAt(null);
    setNow(Date.now());
  }, [liveId]);
  const commentsQuery = useQuery({ queryKey: ["live", liveId, "comments"], queryFn: () => liveService.fetchLiveComments(liveId), refetchInterval: isRealtime ? 30_000 : 5_000, retry: false, enabled: viewer !== null });
  const sendMutation = useMutation({
    mutationFn: (text: string) => liveService.postLiveComment(liveId, text),
    onSuccess: (comment) => {
      setDraft("");
      setNextCommentAt(comment.nextCommentAt ?? new Date(Date.now() + 5_000).toISOString());
      void queryClient.invalidateQueries({ queryKey: ["live", liveId, "comments"] });
    },
    onError: (error) => {
      if (error instanceof WebappRequestError && error.code === "SLOW_MODE") {
        const seconds = error.retryAfterSeconds ?? (Number(error.details?.retryAfterSeconds) || 5);
        setNextCommentAt(new Date(Date.now() + seconds * 1_000).toISOString());
        return;
      }
      showToast({ text: readErrorMessageForDisplay(error), tone: "error" });
    },
  });
  useEffect(() => {
    if (!nextCommentAt) return;
    const timer = setInterval(() => {
      const current = Date.now();
      setNow(current);
      if (!Number.isFinite(Date.parse(nextCommentAt)) || Date.parse(nextCommentAt) <= current) {
        setNextCommentAt(null);
        clearInterval(timer);
      }
    }, 250);
    return () => clearInterval(timer);
  }, [nextCommentAt]);
  const cooldownSeconds = nextCommentAt ? Math.max(0, Math.ceil((Date.parse(nextCommentAt) - now) / 1_000)) : 0;

  function submitDraft(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = draft.trim();
    if (text && cooldownSeconds === 0) requireAuthThen(() => sendMutation.mutate(text), "Sign in to chat in this live.");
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
      <form className={panelStyles.chatComposer} onSubmit={submitDraft}>
        <label htmlFor="live-chat-input" className="visuallyHidden">
          Say something
        </label>
        <input id="live-chat-input" className={panelStyles.chatInput} value={draft} maxLength={200} placeholder="Say something…" onChange={(event) => setDraft(event.target.value)} />
        <button type="submit" className={panelStyles.chatSend} disabled={!draft.trim() || sendMutation.isPending || cooldownSeconds > 0} aria-live="polite">
          {cooldownSeconds > 0 ? `${cooldownSeconds}s` : "Send"}
        </button>
      </form>
    </section>
  );
}
