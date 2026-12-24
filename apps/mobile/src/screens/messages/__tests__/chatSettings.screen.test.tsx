import { cleanup, fireEvent, render } from "@testing-library/react-native";
import type React from "react";

const mockMutate = jest.fn();
const mockChatSettings = {
  messageRequestsFrom: "followers",
  commentAudience: "everyone",
  preventDirectGroupAdds: false,
  notifications: { messages: true, requests: true, groups: true, streakReminders: true, showMessagePreview: true, sound: true, vibration: true, bubbles: false, bubbleMode: "selected", bubbleConversationIds: [], bubbleExcludedConversationIds: [] },
};

jest.mock("@react-navigation/native", () => ({ useNavigation: () => ({ navigate: jest.fn() }) }));
jest.mock("@/components/chatSafety/chatSettings.hook", () => ({
  useChatSettingsQuery: () => ({ isLoading: false, isError: false, data: mockChatSettings, refetch: jest.fn() }),
  useUpdateChatSettingsMutation: () => ({ mutate: mockMutate, isPending: false, isError: false }),
}));
jest.mock("@/components/chatSafety/chatLockGate", () => ({ ChatLockGate: ({ children }: React.PropsWithChildren) => children }));
jest.mock("@/components/chatSafety/groupInvitationPrivacyRow", () => ({ GroupInvitationPrivacyRow: () => null }));
jest.mock("@/components/settings/settingsPage", () => ({ SettingsPage: ({ children }: React.PropsWithChildren) => {
  const { View } = jest.requireActual<typeof import("react-native")>("react-native");
  return <View>{children}</View>;
} }));
jest.mock("@/components/settings/settingsGroup", () => ({
  SettingsGroup: ({ children }: React.PropsWithChildren) => {
    const { View } = jest.requireActual<typeof import("react-native")>("react-native");
    return <View>{children}</View>;
  },
  SettingsRow: ({ label, trailing, accessibilityHint, disabled, onPress }: { label: string; trailing?: { text: string } | "none"; accessibilityHint?: string; disabled?: boolean; onPress?: () => void }) => {
    const { Pressable, Text } = jest.requireActual<typeof import("react-native")>("react-native");
    const selected = trailing && trailing !== "none" ? trailing.text : "";
    return <Pressable accessibilityRole="button" accessibilityLabel={selected ? `${label}, ${selected}` : label} accessibilityHint={accessibilityHint} accessibilityState={{ disabled }} disabled={disabled} onPress={onPress}><Text>{selected ? `${label} ${selected}` : label}</Text></Pressable>;
  },
}));
jest.mock("@/components/ui/text", () => ({ Text: ({ children, ...props }: React.ComponentProps<typeof import("react-native").Text>) => {
  const { Text } = jest.requireActual<typeof import("react-native")>("react-native");
  return <Text {...props}>{children}</Text>;
} }));
jest.mock("@/components/ui/errorState", () => ({ ErrorState: () => null }));
jest.mock("@/components/ui/listSkeleton", () => ({ ListSkeleton: () => null }));
jest.mock("@/theme", () => ({ useTheme: () => ({ colors: { primary: "primary", textSubtle: "subtle", textMuted: "muted", error: "error" } }) }));
jest.mock("@/store/chatLock.store", () => ({ useChatLockStore: () => ({ isPasscodeSet: false, refreshPasscodeFlag: jest.fn().mockResolvedValue(undefined) }) }));

import { ChatSettingsScreen } from "../chatSettings.screen";

describe("ChatSettingsScreen comment audience", () => {
  afterEach(() => {
    cleanup();
    mockMutate.mockClear();
  });

  it("offers all five account-wide comment audiences and explains post-level restrictions only narrow them", async () => {
    const view = await render(<ChatSettingsScreen />);

    expect(view.getByText("Who can comment on your posts and reels")).toBeTruthy();
    expect(view.getByText(/applies to existing and future posts and reels/i)).toBeTruthy();
    expect(view.getByText(/never broader/i)).toBeTruthy();
    expect(view.getByLabelText("Everyone, Selected").props.accessibilityHint).toContain("subject to each post's reply setting");
    expect(view.getAllByLabelText("People I follow")).toHaveLength(2);
    expect(view.getByLabelText("People who follow me")).toBeTruthy();
    expect(view.getByLabelText("People I mention")).toBeTruthy();
    expect(view.getAllByLabelText("Nobody")).toHaveLength(2);
  });

  it("PATCHes only the selected account-wide comment audience", async () => {
    const view = await render(<ChatSettingsScreen />);
    await fireEvent.press(view.getByLabelText("People I mention"));
    expect(mockMutate).toHaveBeenCalledWith({ commentAudience: "mentioned" });
  });

  it("updates message requests without changing the comment audience", async () => {
    const view = await render(<ChatSettingsScreen />);
    expect(view.getByLabelText("Followers, Selected")).toBeTruthy();
    await fireEvent.press(view.getAllByLabelText("Nobody")[0]!);
    expect(mockMutate).toHaveBeenCalledTimes(1);
    expect(mockMutate).toHaveBeenCalledWith({ messageRequestsFrom: "nobody" });
  });
});
