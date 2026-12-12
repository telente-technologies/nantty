import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";

import { Cancel20Icon } from "@/components/icons";
import { Text } from "@/components/ui/text";
import { colors } from "@/constants/colors.constant";
import { feedFeedbackService } from "@/services/feed/feedFeedback.service";
import { showToast } from "@/store/toast.store";
import type { TopicFeedbackSentiment } from "@/types";
import { applyTopicFeedbackToCache, topicFeedbackToastText, type InfinitePostPages } from "@/utils/topicCheckIn.util";

export interface ClipTopicCheckInProps {
  readonly postId: string;
  readonly topic: string;
}

export function ClipTopicCheckIn({ postId, topic }: ClipTopicCheckInProps) {
  const queryClient = useQueryClient();
  const [isHidden, setIsHidden] = useState(false);
  const feedback = useMutation({
    mutationFn: (sentiment: TopicFeedbackSentiment) => feedFeedbackService.sendTopicFeedback(postId, topic, sentiment),
    onSuccess: (result) => {
      for (const queryKey of [["clips"], ["feed"]]) queryClient.setQueriesData<InfinitePostPages>({ queryKey }, (data) => applyTopicFeedbackToCache(data, postId, result.topic, result.sentiment));
      const text = topicFeedbackToastText(result.sentiment);
      if (text) showToast(text, { tone: "success" });
    },
    onError: (_error, sentiment) => {
      if (sentiment === "dismissed") return;
      setIsHidden(false);
      showToast("Couldn't save your choice. Try again.", { tone: "error" });
    },
  });
  if (isHidden) return null;
  const answer = (sentiment: TopicFeedbackSentiment) => {
    setIsHidden(true);
    feedback.mutate(sentiment);
  };
  return (
    <View style={styles.card} accessibilityRole="summary" accessibilityLabel="Personalise your Reels">
      <View style={styles.header}>
        <View style={styles.headerText}>
          <Text size={14} weight={700} lineHeight={18} color={colors.white}>Interested in more videos like this?</Text>
          <Text size={12} lineHeight={16} color={colors.white} style={styles.topic}>#{topic}</Text>
        </View>
        <Pressable accessibilityRole="button" accessibilityLabel="Dismiss" hitSlop={8} disabled={feedback.isPending} onPress={() => answer("dismissed")} style={styles.dismiss}>
          <Cancel20Icon color={colors.white} />
        </Pressable>
      </View>
      <View style={styles.actions}>
        <Pressable accessibilityRole="button" disabled={feedback.isPending} onPress={() => answer("interested")} style={styles.action}>
          <Text size={13} weight={700} lineHeight={16} color={colors.white}>Interested</Text>
        </Pressable>
        <Pressable accessibilityRole="button" disabled={feedback.isPending} onPress={() => answer("notInterested")} style={styles.action}>
          <Text size={13} weight={700} lineHeight={16} color={colors.white}>Not interested</Text>
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { gap: 10, padding: 12, borderRadius: 14, backgroundColor: "rgba(0,0,0,0.6)" },
  header: { flexDirection: "row", alignItems: "flex-start", gap: 8 },
  headerText: { flex: 1, gap: 2 },
  topic: { opacity: 0.85 },
  dismiss: { width: 28, height: 28, alignItems: "center", justifyContent: "center" },
  actions: { flexDirection: "row", gap: 8 },
  action: { minHeight: 36, paddingHorizontal: 14, borderRadius: 18, borderWidth: 1, borderColor: colors.white, justifyContent: "center" },
});
