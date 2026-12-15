"use client";

import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { ModalDialog } from "@/components/ui/modalDialog";
import { showToast } from "@/components/ui/toast";
import { postsService } from "@/services/posts.service";
import type { Post } from "@/types";
import { useSession } from "@/components/providers/sessionProvider";
import { SensitiveContentGate } from "./sensitiveContentGate";

import styles from "./feedPostEditDialog.module.css";

export function FeedPostEditDialog({ post, mode, onClose }: { readonly post: Post | null; readonly mode: "edit" | "history" | null; readonly onClose: () => void }) {
  const queryClient = useQueryClient();
  const { viewer } = useSession();
  const [text, setText] = useState(post?.text ?? "");
  const [now, setNow] = useState(Date.now());
  useEffect(() => setText(post?.text ?? ""), [post?.id, post?.text, mode]);
  const historyKey = ["post-edit-history", viewer?.id ?? "anonymous", post?.id] as const;
  const history = useQuery({ queryKey: historyKey, queryFn: () => postsService.fetchPostEditHistory(post?.id ?? ""), enabled: post !== null && mode === "history" });
  const visibleHistory = useMemo(() => (history.data ?? []).filter((entry) => Date.parse(entry.expiresAt) > now), [history.data, now]);
  useEffect(() => {
    if (mode !== "history") return;
    const nextExpiry = (history.data ?? []).map((entry) => Date.parse(entry.expiresAt)).filter((expiry) => expiry > now).sort((left, right) => left - right)[0];
    if (nextExpiry === undefined) return;
    const timer = window.setTimeout(() => { setNow(Date.now()); void history.refetch(); }, Math.min(2_147_000_000, Math.max(0, nextExpiry - now + 1)));
    return () => window.clearTimeout(timer);
  }, [history.data, history.refetch, mode, now]);
  const save = useMutation({
    mutationFn: () => postsService.editFeedPost(post?.id ?? "", text),
    onSuccess: (updated) => {
      queryClient.setQueryData(["post", updated.id], updated);
      void queryClient.invalidateQueries({ queryKey: ["feed"] });
      void queryClient.invalidateQueries({ queryKey: ["profile", "posts"] });
      void queryClient.invalidateQueries({ queryKey: ["posts", updated.id, "linkPreview"] });
      void queryClient.invalidateQueries({ queryKey: ["post-edit-history", viewer?.id ?? "anonymous", updated.id] });
      showToast({ text: "Post updated" });
      onClose();
    },
    onError: () => showToast({ text: "Couldn't update this post. Refresh and try again.", tone: "error" }),
  });
  const isOpen = post !== null && mode !== null;
  return (
    <ModalDialog
      isOpen={isOpen}
      onClose={onClose}
      title={mode === "history" ? "Edit history" : "Edit post"}
      description={mode === "history" ? "Previous versions are available for 30 days after each edit." : "Only the post text can be changed. Reels cannot be edited here."}
      busy={save.isPending}
      footer={mode === "edit" ? <><button type="button" disabled={save.isPending} onClick={onClose}>Cancel</button><button type="button" disabled={save.isPending || text.trim() === post?.text || text.length > 2200} onClick={() => save.mutate()}>Save changes</button></> : <button type="button" onClick={onClose}>Done</button>}
    >
      {mode === "edit" ? <label className={styles.label}>Post text<textarea autoFocus maxLength={2200} value={text} onChange={(event) => setText(event.target.value)} /><span>{text.length}/2200</span></label> : (
        <div className={styles.history}>
          <SensitiveContentGate postId={post?.id ?? ""} sensitive={post?.sensitive}>
            {history.isLoading ? <p>Loading edit history…</p> : history.isError ? <p>Couldn't load edit history. Try again.</p> : visibleHistory.length ? visibleHistory.map((entry) => <article key={`${entry.editedAt}-${entry.text}`}><time dateTime={entry.editedAt}>{new Date(entry.editedAt).toLocaleString()}</time><p>{entry.text || "(No text)"}</p></article>) : <p>No previous versions are available.</p>}
          </SensitiveContentGate>
        </div>
      )}
    </ModalDialog>
  );
}
