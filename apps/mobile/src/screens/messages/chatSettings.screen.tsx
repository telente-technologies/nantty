import { useNavigation } from "@react-navigation/native";
import { useEffect } from "react";
import { StyleSheet } from "react-native";

import { ChatLockGate } from "@/components/chatSafety/chatLockGate";
import { useChatSettingsQuery, useUpdateChatSettingsMutation } from "@/components/chatSafety/chatSettings.hook";
import { GroupInvitationPrivacyRow } from "@/components/chatSafety/groupInvitationPrivacyRow";
import { SettingsGroup, SettingsRow } from "@/components/settings/settingsGroup";
import { SettingsPage } from "@/components/settings/settingsPage";
import { ErrorState } from "@/components/ui/errorState";
import { ListSkeleton } from "@/components/ui/listSkeleton";
import { Text } from "@/components/ui/text";
import { useTheme } from "@/theme";
import { useChatLockStore } from "@/store/chatLock.store";
import type { CommentAudience, MessageRequestAudience } from "@/types";

const AUDIENCE_OPTIONS: readonly { readonly value: MessageRequestAudience; readonly label: string }[] = [
  { value: "everyone", label: "Everyone" },
  { value: "following", label: "People I follow" },
  { value: "followers", label: "Followers" },
  { value: "nobody", label: "Nobody" },
];

const COMMENT_AUDIENCE_OPTIONS: readonly { readonly value: CommentAudience; readonly label: string; readonly hint: string }[] = [
  { value: "everyone", label: "Everyone", hint: "Anyone signed in, subject to each post's reply setting." },
  { value: "following", label: "People I follow", hint: "Only accounts you follow, subject to each post's reply setting." },
  { value: "followers", label: "People who follow me", hint: "Only your followers, subject to each post's reply setting." },
  { value: "mentioned", label: "People I mention", hint: "Only people mentioned in each post, subject to that post's reply setting." },
  { value: "off", label: "Nobody", hint: "Comments are off for your posts and reels." },
];

export function ChatSettingsScreen() {
  const { colors } = useTheme();
  const navigation = useNavigation();
  const settings = useChatSettingsQuery();
  const updateSettings = useUpdateChatSettingsMutation();
  const { isPasscodeSet, refreshPasscodeFlag } = useChatLockStore();

  useEffect(() => {
    refreshPasscodeFlag().catch(() => undefined);
  }, [refreshPasscodeFlag]);

  return (
    <ChatLockGate>
      <SettingsPage title="Chat settings" contentTopSpacing={24} gap={32}>
        {settings.isLoading ? (
          <ListSkeleton rows={4} avatarSize={24} />
        ) : settings.isError || !settings.data ? (
          <ErrorState error={settings.error} message="Couldn't load chat settings." onRetry={() => settings.refetch()} />
        ) : (
          <>
            <SettingsGroup>
              <Text size={13} weight={600} lineHeight={18} style={styles.groupTitle}>Who can send you message requests</Text>
              {AUDIENCE_OPTIONS.map((option) => (
                <SettingsRow
                  key={option.value}
                  label={option.label}
                  trailing={settings.data.messageRequestsFrom === option.value ? { text: "Selected" } : "none"}
                  disabled={updateSettings.isPending}
                  onPress={() => updateSettings.mutate({ messageRequestsFrom: option.value })}
                />
              ))}
            </SettingsGroup>
            <SettingsGroup>
              <Text size={13} weight={600} lineHeight={18} style={styles.groupTitle}>Who can comment on your posts and reels</Text>
              <Text size={12} lineHeight={17} color={colors.textMuted} style={styles.groupDescription}>
                This applies to existing and future posts and reels. A post’s own reply setting can make this more restrictive, never broader.
              </Text>
              {COMMENT_AUDIENCE_OPTIONS.map((option) => (
                <SettingsRow
                  key={option.value}
                  label={option.label}
                  trailing={settings.data.commentAudience === option.value ? { text: "Selected" } : "none"}
                  accessibilityHint={option.hint}
                  disabled={updateSettings.isPending}
                  onPress={() => updateSettings.mutate({ commentAudience: option.value })}
                />
              ))}
            </SettingsGroup>
            {updateSettings.isError ? (
              <Text size={12} lineHeight={17} color={colors.error} accessibilityRole="alert">
                Couldn’t save that chat setting. Your previous choice is still active. Try again.
              </Text>
            ) : null}
            <SettingsGroup>
              <GroupInvitationPrivacyRow
                enabled={settings.data.preventDirectGroupAdds}
                disabled={updateSettings.isPending}
                hasError={updateSettings.isError}
                onChange={(value) => updateSettings.mutate({ preventDirectGroupAdds: value })}
              />
            </SettingsGroup>
            <SettingsGroup>
              <SettingsRow label="Chat passcode" trailing={{ text: isPasscodeSet ? "On" : "Off", color: isPasscodeSet ? colors.primary : colors.textSubtle }} onPress={() => navigation.navigate("ChatPasscode")} />
              <SettingsRow label="Push notifications" onPress={() => navigation.navigate("ChatNotificationSettings")} />
              <SettingsRow label="Blocked accounts" onPress={() => navigation.navigate("BlockedUsers")} />
            </SettingsGroup>
            <Text size={12} lineHeight={17} color={colors.textMuted} accessibilityRole="text">
              Photos, videos and voice notes in chats are deleted automatically 30 days after they are sent. Your text messages are kept.
            </Text>
            <Text size={12} lineHeight={17} color={colors.textMuted}>
              Messages are end-to-end encrypted. Only you and the people in the chat can read them.
            </Text>
          </>
        )}
      </SettingsPage>
    </ChatLockGate>
  );
}

const styles = StyleSheet.create({
  groupTitle: { paddingHorizontal: 16, paddingTop: 14, paddingBottom: 6 },
  groupDescription: { paddingHorizontal: 16, paddingBottom: 8 },
});
