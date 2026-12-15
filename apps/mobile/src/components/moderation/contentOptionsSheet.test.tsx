import { act, fireEvent, render, screen, waitFor } from "@testing-library/react-native";

const mockSendFeedback = jest.fn();
const mockToast = jest.fn();
const mockClient = {};

jest.mock("@react-navigation/native", () => ({ useNavigation: () => ({}) }));
jest.mock("@tanstack/react-query", () => ({ useQueryClient: () => mockClient }));
jest.mock("expo-clipboard", () => ({ setStringAsync: jest.fn() }));
jest.mock("@/components/icons", () => ({
  Link24Icon: () => null, RocketLaunch24Icon: () => null, EyeClosed20Icon: () => null,
  EyeSlash24Icon: () => null, ShareFat24Icon: () => null, Warning20Icon: () => null,
}));
jest.mock("@/components/ui/actionSheet", () => ({
  ActionSheet: ({ visible, options }: { visible: boolean; options: { label: string; disabled?: boolean; onPress: () => void }[] }) => {
    const React = jest.requireActual<typeof import("react")>("react");
    const { Pressable, Text } = jest.requireActual<typeof import("react-native")>("react-native");
    return visible ? options.map((option) => React.createElement(Pressable, { key: option.label, accessibilityRole: "button", accessibilityLabel: option.label, accessibilityState: { disabled: !!option.disabled }, disabled: option.disabled, onPress: option.onPress }, React.createElement(Text, null, option.label))) : null;
  },
}));
jest.mock("@/components/ui/bottomSheet", () => ({ BottomSheet: () => null }));
jest.mock("@/components/ui/text", () => ({ Text: () => null }));
jest.mock("./authorActionsSheet", () => ({ AuthorActionsSheet: () => null }));
jest.mock("./reportSheet", () => ({
  ReportSheet: ({ target, onSubmitted }: { target: { targetType: "post"; targetId: string } | null; onSubmitted: (reason: string, submittedTarget: { targetType: "post"; targetId: string }) => void }) => {
    const React = jest.requireActual<typeof import("react")>("react");
    const { Pressable } = jest.requireActual<typeof import("react-native")>("react-native");
    return target ? React.createElement(Pressable, { accessibilityLabel: "Submit spam", onPress: () => onSubmitted("spam", target) }) : null;
  },
}));
jest.mock("@/services/feed/feedFeedback.service", () => ({ sendFeedFeedbackAndHidePost: (...args: unknown[]) => mockSendFeedback(...args) }));
jest.mock("@/store/auth.store", () => ({ useAuthStore: (selector: (state: { user: { id: string } }) => unknown) => selector({ user: { id: "viewer" } }) }));
jest.mock("@/store/toast.store", () => ({ showToast: (...args: unknown[]) => mockToast(...args) }));
jest.mock("@/utils/requireAuth.util", () => ({ requireAuthAfterClosingModal: (_close: () => void, action: () => void) => { action(); return true; } }));

import { ContentOptionsSheet } from "./contentOptionsSheet";

const target = { targetType: "post" as const, targetId: "post-1", authorId: "author" };

beforeEach(() => {
  mockSendFeedback.mockReset();
  mockToast.mockReset();
});

describe("content feedback options", () => {
  it("disables repeat feedback while pending and notifies on failure", async () => {
    let rejectFeedback: (error: Error) => void = () => { throw new Error("Request not started"); };
    mockSendFeedback.mockImplementation(() => new Promise((_, reject) => { rejectFeedback = reject; }));
    const onClose = jest.fn();
    await render(<ContentOptionsSheet target={target} onClose={onClose} />);

    await act(async () => {
      fireEvent.press(screen.getByLabelText("Not interested in this post"));
    });
    expect(screen.getByLabelText("Updating feed…").props.accessibilityState.disabled).toBe(true);
    fireEvent.press(screen.getByLabelText("Hide this post"));
    expect(mockSendFeedback).toHaveBeenCalledTimes(1);
    expect(onClose).toHaveBeenCalledTimes(1);
    await act(async () => rejectFeedback(new Error("offline")));
    await waitFor(() => expect(mockToast).toHaveBeenCalledWith("Couldn't update your feed. Try again.", { tone: "error" }));
    expect(screen.getByLabelText("Not interested in this post").props.accessibilityState.disabled).toBe(false);
  });

  it("uses the submitted spam target after the parent clears its target without closing again", async () => {
    mockSendFeedback.mockResolvedValue(undefined);
    const onClose = jest.fn();
    const onContentHidden = jest.fn();
    const view = await render(<ContentOptionsSheet target={target} onClose={onClose} onContentHidden={onContentHidden} />);
    fireEvent.press(screen.getByLabelText("Mark as spam"));
    expect(onClose).toHaveBeenCalledTimes(1);
    await view.rerender(<ContentOptionsSheet target={null} onClose={onClose} onContentHidden={onContentHidden} />);

    fireEvent.press(screen.getByLabelText("Submit spam"));

    await waitFor(() => expect(onContentHidden).toHaveBeenCalledWith("post-1"));
    expect(mockSendFeedback).toHaveBeenCalledWith(mockClient, "post-1", "not_interested");
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
