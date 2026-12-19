import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react-native";
import type { PropsWithChildren } from "react";
import { Alert } from "react-native";

import { ReplySettingsSheet } from "../replySettingsSheet";
import { AuthorActionsSheet } from "@/components/moderation/authorActionsSheet";
import { accountControlsService } from "@/services/social/accountControls.service";
import { followsService } from "@/services/social/follows.service";
import { postsService } from "@/services/content/posts.service";
import type { Post } from "@/types";

jest.mock("@/components/ui/bottomSheet", () => {
  const { View } = jest.requireActual<typeof import("react-native")>("react-native");
  return { BottomSheet: ({ visible, children }: PropsWithChildren<{ visible: boolean }>) => visible ? <View>{children}</View> : null };
});
jest.mock("@/services/social/accountControls.service", () => ({
  accountControlsService: {
    fetchMuteStatus: jest.fn(), fetchLists: jest.fn(), muteUser: jest.fn(), unmuteUser: jest.fn(),
    createList: jest.fn(), addToList: jest.fn(), removeFromList: jest.fn(),
  },
}));
jest.mock("@/services/social/follows.service", () => ({
  followsService: {
    fetchFollowStatus: jest.fn(), fetchBlockStatus: jest.fn(), followUser: jest.fn(),
    unfollowUser: jest.fn(), blockUser: jest.fn(), unblockUser: jest.fn(),
  },
}));
jest.mock("@/services/content/posts.service", () => ({ postsService: { updateReplySettings: jest.fn() } }));
jest.mock("@/store/toast.store", () => ({ showToast: jest.fn() }));

const post = { id: "p1", replyPolicy: "everyone", viewerCanReply: true } as Post;

function setup() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity }, mutations: { gcTime: Infinity } } });
  const invalidate = jest.spyOn(client, "invalidateQueries");
  return { client, invalidate };
}

beforeEach(() => {
  jest.clearAllMocks();
  jest.mocked(followsService.fetchFollowStatus).mockResolvedValue({ state: "requested" } as never);
  jest.mocked(followsService.fetchBlockStatus).mockResolvedValue({ blocked: false } as never);
  jest.mocked(accountControlsService.fetchMuteStatus).mockResolvedValue({ muted: false } as never);
  jest.mocked(accountControlsService.fetchLists).mockResolvedValue([{ id: "l1", name: "Friends", containsTarget: false }] as never);
  jest.mocked(followsService.unfollowUser).mockResolvedValue(undefined as never);
  jest.mocked(followsService.blockUser).mockResolvedValue(undefined as never);
  jest.mocked(accountControlsService.muteUser).mockResolvedValue(undefined as never);
  jest.mocked(accountControlsService.addToList).mockResolvedValue(undefined as never);
});

it("updates reply settings once and refreshes the suggested reel surfaces", async () => {
  const { client, invalidate } = setup();
  const close = jest.fn();
  const updated = { ...post, replyPolicy: "off", viewerCanReply: false };
  jest.mocked(postsService.updateReplySettings).mockResolvedValue(updated as Post);
  client.setQueryData(["clips", "forYou"], { pages: [{ data: [post] }], pageParams: [null] });
  await render(<QueryClientProvider client={client}><ReplySettingsSheet post={post} onClose={close} /></QueryClientProvider>);
  await fireEvent.press(screen.getByRole("button", { name: "Off" }));
  await waitFor(() => expect(client.getQueryData(["post", "p1"])).toEqual(updated));
  expect(close).toHaveBeenCalledTimes(1);
  expect(postsService.updateReplySettings).toHaveBeenCalledWith("p1", "off");
  expect(client.getQueryData(["clips", "forYou"])).toMatchObject({ pages: [{ data: [{ viewerCanReply: false }] }] });
  expect(invalidate).toHaveBeenCalledWith({ queryKey: ["suggestedClipsStream"] });
  expect(invalidate).toHaveBeenCalledWith({ queryKey: ["suggestedVideos"] });
});

it("cancels a pending follow request and refreshes suggested reels", async () => {
  const { client, invalidate } = setup();
  await render(<QueryClientProvider client={client}><AuthorActionsSheet accountId="u1" username="author" onClose={jest.fn()} /></QueryClientProvider>);
  await fireEvent.press(await screen.findByRole("button", { name: "Cancel follow request" }));
  await waitFor(() => expect(followsService.unfollowUser).toHaveBeenCalledWith("u1"));
  await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: ["suggestedVideos"] }));
  expect(invalidate).toHaveBeenCalledWith({ queryKey: ["suggestedClipsStream"] });
});

it("adds an author to a list", async () => {
  const { client, invalidate } = setup();
  const close = jest.fn();
  await render(<QueryClientProvider client={client}><AuthorActionsSheet accountId="u1" username="author" onClose={close} /></QueryClientProvider>);
  await fireEvent.press(screen.getByRole("button", { name: "Add to or remove from Lists" }));
  await fireEvent.press(await screen.findByRole("button", { name: "＋  Add to Friends" }));
  await waitFor(() => expect(accountControlsService.addToList).toHaveBeenCalledWith("l1", "u1"));
  expect(invalidate).toHaveBeenCalledWith({ queryKey: ["account-controls", "lists", "u1"] });
});

it("mutes the author and refreshes suggested reels", async () => {
  const { client, invalidate } = setup();
  await render(<QueryClientProvider client={client}><AuthorActionsSheet accountId="u1" username="author" onClose={jest.fn()} /></QueryClientProvider>);
  await waitFor(() => expect(screen.getByRole("button", { name: "Mute" }).props.accessibilityState.disabled).toBe(false));
  await fireEvent.press(screen.getByRole("button", { name: "Mute" }));
  await waitFor(() => expect(accountControlsService.muteUser).toHaveBeenCalledWith("u1"));
  await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: ["suggestedClipsStream"] }));
});

it("confirms before blocking and refreshes suggested reels", async () => {
  const { client, invalidate } = setup();
  const alert = jest.spyOn(Alert, "alert").mockImplementation(() => undefined);
  const close = jest.fn();
  await render(<QueryClientProvider client={client}><AuthorActionsSheet accountId="u1" username="author" onClose={close} /></QueryClientProvider>);
  await waitFor(() => expect(screen.getByRole("button", { name: "Block account" }).props.accessibilityState.disabled).toBe(false));
  await fireEvent.press(screen.getByRole("button", { name: "Block account" }));
  expect(followsService.blockUser).not.toHaveBeenCalled();
  const buttons = alert.mock.calls[0]?.[2];
  await act(() => buttons?.[1]?.onPress?.());
  await waitFor(() => expect(close).toHaveBeenCalledTimes(1));
  expect(followsService.blockUser).toHaveBeenCalledWith("u1");
  expect(invalidate).toHaveBeenCalledWith({ queryKey: ["suggestedVideos"] });
  alert.mockRestore();
});
