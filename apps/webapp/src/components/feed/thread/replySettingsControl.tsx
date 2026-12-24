"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Dialog } from "@/components/ui/dialog";
import { ReplyActionIcon } from "@/components/ui/icons";
import { showToast } from "@/components/ui/toast";
import { replyPolicyLabel, replyPolicyOptions } from "@/config/postAudience.config";
import { readErrorMessageForDisplay } from "@/services/clientApi.service";
import { postsService } from "@/services/posts.service";
import type { Post, ReplyPolicy } from "@/types";

import settingsStyles from "@/components/settings/settings.module.css";
import styles from "./thread.module.css";

export function ReplySettingsDialog({ post, isOpen, onClose }: { readonly post: Post; readonly isOpen: boolean; readonly onClose: () => void }) {
  const queryClient = useQueryClient();
  const current = post.replyPolicy ?? "everyone";
  const update = useMutation({
    mutationFn: (replyPolicy: ReplyPolicy) => postsService.updateReplySettings(post.id, replyPolicy),
    onSuccess: (updated) => {
      queryClient.setQueryData(["post", post.id], updated);
      void queryClient.invalidateQueries({ queryKey: ["feed"] });
      void queryClient.invalidateQueries({ queryKey: ["clips"] });
      void queryClient.invalidateQueries({ queryKey: ["suggestedClipsStream"] });
      void queryClient.invalidateQueries({ queryKey: ["suggestedVideos"] });
      showToast({ text: updated.replyPolicy === "off" ? "Comments are turned off" : "Reply settings saved" });
      onClose();
    },
    onError: (error) => showToast({ text: readErrorMessageForDisplay(error), tone: "error" }),
  });
  return (
    <Dialog isOpen={isOpen} onClose={onClose} title="Who can reply?" description="Choose who can reply to this post. You can always reply." layout="sheet" size="small" icon={<ReplyActionIcon size={24} />}>
      <fieldset className={settingsStyles.radioGroup} disabled={update.isPending}>
        <legend className="visuallyHidden">Who can reply</legend>
        {replyPolicyOptions.map((option) => (
          <label key={option.value} className={settingsStyles.radioRow}>
            <input type="radio" name={`reply-policy-${post.id}`} value={option.value} checked={current === option.value} onChange={() => update.mutate(option.value)} />
            <span>
              <span className={settingsStyles.toggleLabel}>{option.label}</span>
              <span className={settingsStyles.muted}>{option.detail}</span>
            </span>
          </label>
        ))}
      </fieldset>
    </Dialog>
  );
}

export function ReplySettingsControl({ post }: { readonly post: Post }) {
  const [isOpen, setIsOpen] = useState(false);
  return (
    <div className={styles.replySettings}>
      <span>
        Who can reply: <strong>{replyPolicyLabel(post.replyPolicy ?? "everyone")}</strong>
      </span>
      <button type="button" className={styles.textAction} onClick={() => setIsOpen(true)} aria-haspopup="dialog">
        Change
      </button>
      <ReplySettingsDialog post={post} isOpen={isOpen} onClose={() => setIsOpen(false)} />
    </div>
  );
}
