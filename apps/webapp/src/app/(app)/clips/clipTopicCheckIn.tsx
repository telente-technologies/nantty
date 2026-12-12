"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { CloseIcon } from "@/components/ui/icons";
import { showToast } from "@/components/ui/toast";
import { readErrorMessageForDisplay } from "@/services/clientApi.service";
import { feedsService } from "@/services/feeds.service";
import type { TopicFeedbackSentiment } from "@/types";
import { applyTopicFeedbackToCache, topicFeedbackToastText, type InfinitePostPages } from "@/utils/topicCheckIn.util";

import styles from "./clipTopicCheckIn.module.css";

export function ClipTopicCheckIn({ postId, topic }: { readonly postId: string; readonly topic: string }) {
  const queryClient = useQueryClient();
  const [isHidden, setIsHidden] = useState(false);
  const feedback = useMutation({
    mutationFn: (sentiment: TopicFeedbackSentiment) => feedsService.sendTopicFeedback(postId, topic, sentiment),
    onSuccess: (result) => {
      for (const queryKey of [["clips"], ["feed"]]) queryClient.setQueriesData<InfinitePostPages>({ queryKey }, (data) => applyTopicFeedbackToCache(data, postId, result.topic, result.sentiment));
      const text = topicFeedbackToastText(result.sentiment);
      if (text) showToast({ text });
    },
    onError: (error, sentiment) => {
      if (sentiment === "dismissed") return;
      setIsHidden(false);
      showToast({ text: readErrorMessageForDisplay(error), tone: "error" });
    },
  });
  if (isHidden) return null;
  const answer = (sentiment: TopicFeedbackSentiment) => {
    setIsHidden(true);
    feedback.mutate(sentiment);
  };
  return (
    <section className={styles.checkIn} aria-label="Personalise your Reels">
      <p className={styles.question}>Interested in more videos like this?</p>
      <p className={styles.topic}>#{topic}</p>
      <div className={styles.actions}>
        <button type="button" className={styles.action} disabled={feedback.isPending} onClick={() => answer("interested")}>Interested</button>
        <button type="button" className={styles.action} disabled={feedback.isPending} onClick={() => answer("notInterested")}>Not interested</button>
      </div>
      <button type="button" className={styles.dismiss} aria-label="Dismiss" disabled={feedback.isPending} onClick={() => answer("dismissed")}>
        <CloseIcon size={16} />
      </button>
    </section>
  );
}
