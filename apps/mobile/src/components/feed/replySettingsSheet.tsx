import { useMutation, useQueryClient, type InfiniteData } from "@tanstack/react-query";

import { At24Icon, BellSlash24Icon, GlobeHemisphereWest24Icon, UserPlus24Icon, Users24Icon } from "@/components/icons";
import { ActionSheet } from "@/components/ui/actionSheet";
import { replyPolicyOptions } from "@/constants/postAudienceCopy.constant";
import { postsService } from "@/services/content/posts.service";
import { showToast } from "@/store/toast.store";
import type { Page, Post, ReplyPolicy } from "@/types";

export interface ReplySettingsSheetProps {
  readonly post: Post | null;
  readonly onClose: () => void;
}

export function ReplySettingsSheet({ post, onClose }: ReplySettingsSheetProps) {
  const queryClient = useQueryClient();
  const applyEverywhere = (updated: Post) => {
    queryClient.setQueryData(["post", updated.id], updated);
    for (const queryKey of [["feed"], ["clips"]]) {
      queryClient.setQueriesData<InfiniteData<Page<Post>>>({ queryKey }, (cached) =>
        cached?.pages ? { ...cached, pages: cached.pages.map((page) => ({ ...page, data: page.data.map((item) => (item.id === updated.id ? { ...item, replyPolicy: updated.replyPolicy, viewerCanReply: updated.viewerCanReply, replyRestriction: updated.replyRestriction } : item)) })) } : cached,
      );
    }
    void queryClient.invalidateQueries({ queryKey: ["suggestedClipsStream"] });
    void queryClient.invalidateQueries({ queryKey: ["suggestedVideos"] });
  };
  const update = useMutation({
    mutationFn: (replyPolicy: ReplyPolicy) => postsService.updateReplySettings(post?.id ?? "", replyPolicy),
    onSuccess: (updated) => {
      applyEverywhere(updated);
      showToast(updated.replyPolicy === "off" ? "Comments are turned off" : "Reply settings saved", { tone: "success" });
    },
    onError: () => showToast("Couldn't update reply settings. Try again.", { tone: "error" }),
  });
  const current = post?.replyPolicy ?? "everyone";
  return (
    <ActionSheet
      visible={post !== null}
      onClose={onClose}
      closeBeforeSelect={false}
      title="Who can reply?"
      subtitle="Choose who can reply to this post. You can always reply."
      options={replyPolicyOptions.map((option) => ({
        label: option.value === current ? `${option.label} (current)` : option.label,
        detail: option.detail,
        icon:
          option.value === "everyone" ? (
            <GlobeHemisphereWest24Icon size={20} />
          ) : option.value === "following" ? (
            <Users24Icon size={20} />
          ) : option.value === "followers" ? (
            <UserPlus24Icon size={20} />
          ) : option.value === "mentioned" ? (
            <At24Icon size={20} />
          ) : (
            <BellSlash24Icon size={20} />
          ),
        onPress: () => {
          if (option.value !== current) update.mutate(option.value);
          onClose();
        },
      }))}
    />
  );
}
