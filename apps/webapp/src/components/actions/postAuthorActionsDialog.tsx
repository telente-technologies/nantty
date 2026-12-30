"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import { ModalDialog } from "@/components/ui/modalDialog";
import { showToast } from "@/components/ui/toast";
import { followsService } from "@/services/posts.service";
import { readErrorMessageForDisplay } from "@/services/clientApi.service";
import styles from "./postAuthorActionsDialog.module.css";

interface Props {
  readonly isOpen: boolean;
  readonly onClose: () => void;
  readonly accountId: string;
  readonly username: string;
  readonly isFollowing: boolean;
}

export function PostAuthorActionsDialog({ isOpen, onClose, accountId, username }: Props) {
  const client = useQueryClient();
  const followStatus = useQuery({ queryKey: ["account-controls", "follow", accountId], queryFn: () => followsService.fetchFollowStatus(accountId), enabled: isOpen });
  const followState = followStatus.data?.state;
  const following = followState === "accepted" || followState === "requested";
  const [confirmBlock, setConfirmBlock] = useState(false);
  const [newListName, setNewListName] = useState("");
  const mute = useQuery({ queryKey: ["account-controls", "mute", accountId], queryFn: () => followsService.fetchMuteStatus(accountId), enabled: isOpen });
  const block = useQuery({ queryKey: ["account-controls", "block", accountId], queryFn: () => followsService.fetchBlockStatus(accountId), enabled: isOpen });
  const lists = useQuery({ queryKey: ["account-controls", "lists", accountId], queryFn: () => followsService.fetchAccountLists(accountId), enabled: isOpen });
  const refresh = () => { void client.invalidateQueries({ queryKey: ["account-controls"] }); void client.invalidateQueries({ queryKey: ["feed"] }); void client.invalidateQueries({ queryKey: ["clips"] }); void client.invalidateQueries({ queryKey: ["suggestedClipsStream"] }); void client.invalidateQueries({ queryKey: ["suggestedVideos"] }); };
  const follow = useMutation({ mutationFn: async () => { if (following) { await followsService.unfollowUser(accountId); return "none" as const; } return (await followsService.followUser(accountId))?.state ?? "accepted"; }, onSuccess: (state) => { client.setQueryData(["account-controls", "follow", accountId], { state }); refresh(); showToast({ text: state === "requested" ? "Follow request sent" : state === "accepted" ? "Following" : followState === "requested" ? "Follow request cancelled" : "Unfollowed" }); }, onError: (error) => showToast({ text: readErrorMessageForDisplay(error), tone: "error" }) });
  const muteAccount = useMutation({ mutationFn: () => mute.data?.muted ? followsService.unmuteUser(accountId) : followsService.muteUser(accountId), onSuccess: () => { refresh(); showToast({ text: mute.data?.muted ? "Unmuted" : "Muted. They won't be notified." }); }, onError: (error) => showToast({ text: readErrorMessageForDisplay(error), tone: "error" }) });
  const blockAccount = useMutation({ mutationFn: () => block.data?.blocked ? followsService.unblockUser(accountId) : followsService.blockUser(accountId), onSuccess: () => { refresh(); showToast({ text: block.data?.blocked ? "Unblocked" : "Blocked. Their content and interactions are restricted." }); setConfirmBlock(false); onClose(); }, onError: (error) => showToast({ text: readErrorMessageForDisplay(error), tone: "error" }) });
  const createList = useMutation({ mutationFn: () => followsService.createAccountList(newListName.trim()), onSuccess: () => { setNewListName(""); refresh(); showToast({ text: "List created" }); }, onError: (error) => showToast({ text: readErrorMessageForDisplay(error), tone: "error" }) });
  const toggleMember = useMutation({ mutationFn: (list: { id: string; containsTarget: boolean }) => list.containsTarget ? followsService.removeAccountFromList(list.id, accountId) : followsService.addAccountToList(list.id, accountId), onSuccess: () => { refresh(); showToast({ text: "List updated" }); }, onError: (error) => showToast({ text: readErrorMessageForDisplay(error), tone: "error" }) });
  const pending = follow.isPending || muteAccount.isPending || blockAccount.isPending || createList.isPending || toggleMember.isPending;
  return <>
    <ModalDialog isOpen={isOpen} onClose={onClose} title={`@${username}`} description="Manage this account">
      <div className={styles.content}>
        <Button variant="secondary" busy={follow.isPending} disabled={!followStatus.isSuccess} onClick={() => follow.mutate()}>{follow.isPending ? "Updating follow…" : followStatus.isError ? "Could not load follow status" : followState === "requested" ? "Cancel follow request" : following ? "Unfollow" : "Follow"}</Button>
        <Button variant="secondary" busy={muteAccount.isPending} disabled={!mute.isSuccess} onClick={() => muteAccount.mutate()}>{mute.isError ? "Could not load mute status" : muteAccount.isPending ? mute.data?.muted ? "Unmuting…" : "Muting…" : mute.data?.muted ? "Unmute" : "Mute"} · they will not be notified</Button>
        <section aria-label="Lists" className={styles.listGroup}>
          <h3>Lists</h3>
          {lists.isLoading ? <p>Loading your lists…</p> : null}
          {lists.isError ? <p role="alert" className={styles.error}>Could not load lists. Try again.</p> : null}
          {lists.data?.map((list) => <Button key={list.id} variant="secondary" busy={toggleMember.isPending} onClick={() => toggleMember.mutate(list)}>{list.containsTarget ? `Remove from ${list.name}` : `Add to ${list.name}`}</Button>)}
          <div className={styles.listForm}><label>New list name<input value={newListName} maxLength={48} onChange={(event) => setNewListName(event.target.value)} /></label>
          <Button variant="secondary" disabled={!newListName.trim()} busy={createList.isPending} onClick={() => createList.mutate()}>Create list</Button></div>
        </section>
        <Button variant="danger" busy={blockAccount.isPending} disabled={!block.isSuccess || pending} onClick={() => setConfirmBlock(true)}>{block.isError ? "Could not load block status" : block.data?.blocked ? "Unblock account" : "Block account"}</Button>
      </div>
    </ModalDialog>
    <ModalDialog isOpen={confirmBlock} onClose={() => setConfirmBlock(false)} title={block.data?.blocked ? "Unblock this account?" : "Block this account?"} description={block.data?.blocked ? `@${username} will be able to find and interact with you again.` : `@${username} won't be able to contact or interact with you. Their content will be hidden.`} footer={<><Button variant="secondary" onClick={() => setConfirmBlock(false)}>Cancel</Button><Button variant={block.data?.blocked ? "primary" : "danger"} busy={blockAccount.isPending} onClick={() => blockAccount.mutate()}>{block.data?.blocked ? "Unblock" : "Block"}</Button></>}>
      {blockAccount.isError ? <p role="alert" className={styles.error}>{readErrorMessageForDisplay(blockAccount.error)}</p> : null}
    </ModalDialog>
  </>;
}
