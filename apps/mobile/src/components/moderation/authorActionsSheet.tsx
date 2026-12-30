import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Alert, StyleSheet, TextInput, View } from "react-native";

import { ActionSheet } from "@/components/ui/actionSheet";
import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { Text } from "@/components/ui/text";
import { accountControlsService } from "@/services/social/accountControls.service";
import { followsService } from "@/services/social/follows.service";
import { showToast } from "@/store/toast.store";
import { makeThemedStyles, useTheme } from "@/theme";

interface AuthorActionsSheetProps {
  readonly accountId: string | null;
  readonly username?: string;
  readonly isFollowing?: boolean;
  readonly onClose: () => void;
}

export function AuthorActionsSheet({ accountId, username, onClose }: AuthorActionsSheetProps) {
  const { colors } = useTheme();
  const styles = useStyles();
  const client = useQueryClient();
  const [listsOpen, setListsOpen] = useState(false);
  const [listName, setListName] = useState("");
  const followQuery = useQuery({ queryKey: ["account-controls", "follow", accountId], queryFn: () => followsService.fetchFollowStatus(accountId!), enabled: !!accountId });
  const followState = followQuery.data?.state;
  const following = followState === "accepted" || followState === "requested";
  const muteQuery = useQuery({ queryKey: ["account-controls", "mute", accountId], queryFn: () => accountControlsService.fetchMuteStatus(accountId!), enabled: !!accountId });
  const blockQuery = useQuery({ queryKey: ["account-controls", "block", accountId], queryFn: () => followsService.fetchBlockStatus(accountId!), enabled: !!accountId });
  const listsQuery = useQuery({ queryKey: ["account-controls", "lists", accountId], queryFn: () => accountControlsService.fetchLists(accountId!), enabled: !!accountId && listsOpen });
  const refreshFeeds = () => {
    void client.invalidateQueries({ queryKey: ["feed"] });
    void client.invalidateQueries({ queryKey: ["clips"] });
    void client.invalidateQueries({ queryKey: ["suggestedClipsStream"] });
    void client.invalidateQueries({ queryKey: ["suggestedVideos"] });
  };
  const muteMutation = useMutation({ mutationFn: () => muteQuery.data?.muted ? accountControlsService.unmuteUser(accountId!) : accountControlsService.muteUser(accountId!), onSuccess: () => { void client.invalidateQueries({ queryKey: ["account-controls", "mute", accountId] }); refreshFeeds(); showToast(muteQuery.data?.muted ? "Unmuted" : "Muted. They won't be notified."); }, onError: () => showToast("Couldn't update mute settings. Try again.", { tone: "error" }) });
  const followMutation = useMutation({ mutationFn: async () => { if (following) { await followsService.unfollowUser(accountId!); return "none" as const; } return (await followsService.followUser(accountId!)).state; }, onSuccess: (state) => { client.setQueryData(["account-controls", "follow", accountId], (current: typeof followQuery.data) => current ? { ...current, state } : current); refreshFeeds(); showToast(state === "requested" ? "Follow request sent" : state === "accepted" ? "Following" : followState === "requested" ? "Follow request cancelled" : "Unfollowed"); }, onError: () => showToast("Couldn't update follow. Try again.", { tone: "error" }) });
  const blockMutation = useMutation({ mutationFn: () => blockQuery.data?.blocked ? followsService.unblockUser(accountId!) : followsService.blockUser(accountId!), onSuccess: () => { void client.invalidateQueries({ queryKey: ["account-controls", "block", accountId] }); void client.invalidateQueries({ queryKey: ["account-controls", "follow", accountId] }); refreshFeeds(); showToast(blockQuery.data?.blocked ? "Unblocked" : "Blocked. Their content and interactions are restricted."); onClose(); }, onError: () => showToast("Couldn't update block settings. Try again.", { tone: "error" }) });
  const createMutation = useMutation({ mutationFn: () => accountControlsService.createList(listName.trim()), onSuccess: () => { setListName(""); void client.invalidateQueries({ queryKey: ["account-controls", "lists", accountId] }); showToast("List created"); }, onError: () => showToast("Couldn't create the list. Try again.", { tone: "error" }) });
  const memberMutation = useMutation({ mutationFn: (list: { id: string; containsTarget: boolean }) => list.containsTarget ? accountControlsService.removeFromList(list.id, accountId!) : accountControlsService.addToList(list.id, accountId!), onSuccess: () => { void client.invalidateQueries({ queryKey: ["account-controls", "lists", accountId] }); showToast("List updated"); }, onError: () => showToast("Couldn't update the list. Try again.", { tone: "error" }) });
  const isBusy = muteMutation.isPending || followMutation.isPending || blockMutation.isPending;
  const blockLabel = blockQuery.data?.blocked ? "Unblock account" : "Block account";
  const muteLabel = muteQuery.data?.muted ? "Unmute" : "Mute";
  const options = [
    { label: followMutation.isPending ? "Updating follow…" : followQuery.isError ? "Could not load follow status" : followState === "requested" ? "Cancel follow request" : following ? "Unfollow" : "Follow", disabled: isBusy || !followQuery.isSuccess, onPress: () => followMutation.mutate() },
    { label: "Add to or remove from Lists", onPress: () => setListsOpen(true) },
    { label: muteQuery.isError ? "Could not load mute status" : muteMutation.isPending ? muteQuery.data?.muted ? "Unmuting…" : "Muting…" : muteLabel, disabled: isBusy || !muteQuery.isSuccess, detail: "They will not be notified", onPress: () => muteMutation.mutate() },
    { label: blockQuery.isError ? "Could not load block status" : blockMutation.isPending ? blockQuery.data?.blocked ? "Unblocking…" : "Blocking…" : blockLabel, destructive: !blockQuery.data?.blocked, disabled: isBusy || !blockQuery.isSuccess, onPress: () => Alert.alert(blockQuery.data?.blocked ? "Unblock account?" : "Block account?", blockQuery.data?.blocked ? `@${username ?? "this account"} will be able to find and interact with you again.` : `@${username ?? "this account"} won't be able to contact or interact with you, and their content will be hidden.`, [{ text: "Cancel", style: "cancel" }, { text: blockLabel, style: blockQuery.data?.blocked ? "default" : "destructive", onPress: () => blockMutation.mutate() }]) },
  ];
  return <>
    <ActionSheet visible={!!accountId && !listsOpen} onClose={onClose} closeBeforeSelect={false} title={`@${username ?? "account"}`} subtitle="Manage this account" options={options} />
    <BottomSheet visible={!!accountId && listsOpen} onClose={() => setListsOpen(false)} title="Lists" subtitle={`Organize @${username ?? "account"}`} scrollable>
      <View style={styles.body}>
        {listsQuery.isLoading ? <Text size={14}>Loading lists…</Text> : null}
        {listsQuery.isError ? <Text size={14} color={colors.error}>Could not load your lists. Close and try again.</Text> : null}
        {listsQuery.data?.map((list) => <Button key={list.id} title={`${list.containsTarget ? "✓  Remove from" : "＋  Add to"} ${list.name}`} variant="outline" loading={memberMutation.isPending} onPress={() => memberMutation.mutate(list)} />)}
        {listsQuery.data?.length === 0 ? <Text size={13} color={colors.textMuted}>Create a list to organize accounts.</Text> : null}
        <TextInput value={listName} onChangeText={setListName} placeholder="New list name" maxLength={48} accessibilityLabel="New list name" style={styles.input} />
        <Button title="Create list" disabled={!listName.trim()} loading={createMutation.isPending} onPress={() => createMutation.mutate()} />
      </View>
    </BottomSheet>
  </>;
}

const useStyles = makeThemedStyles((colors) => StyleSheet.create({ body: { paddingHorizontal: 16, paddingBottom: 12, gap: 12 }, input: { minHeight: 48, borderWidth: 1, borderColor: colors.divider, borderRadius: 10, paddingHorizontal: 12, color: colors.text } }));
