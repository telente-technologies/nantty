import { fireEvent, render, screen, waitFor } from "@testing-library/react-native";

import { sendFeedFeedbackAndHidePost } from "@/services/feed/feedFeedback.service";
import { showToast } from "@/store/toast.store";

import { ContentOptionsSheet, type ContentOptionsTarget } from "./contentOptionsSheet";

jest.mock("@react-navigation/native", () => ({ useNavigation: () => ({ getState: () => ({ routeNames: [] }) }) }));
jest.mock("@tanstack/react-query", () => ({ useQueryClient: () => ({}) }));
jest.mock("expo-clipboard", () => ({ setStringAsync: jest.fn() }));
jest.mock("@/components/icons", () => ({
  Link24Icon: () => null, RocketLaunch24Icon: () => null, EyeClosed20Icon: () => null,
  EyeSlash24Icon: () => null, ShareFat24Icon: () => null, Warning20Icon: () => null,
}));
jest.mock("@/components/ui/actionSheet", () => {
  const { Pressable, Text, View } = jest.requireActual<typeof import("react-native")>("react-native");
  return { ActionSheet: ({ visible, options }: { visible: boolean; options: { label: string; disabled?: boolean; onPress: () => void }[] }) => visible ? <View>{options.map((option) => <Pressable key={option.label} accessibilityRole="button" accessibilityState={{ disabled: option.disabled }} disabled={option.disabled} onPress={option.onPress}><Text>{option.label}</Text></Pressable>)}</View> : null };
});
jest.mock("@/components/ui/bottomSheet", () => ({ BottomSheet: () => null }));
jest.mock("@/components/ui/text", () => ({ Text: () => null }));
jest.mock("./authorActionsSheet", () => ({ AuthorActionsSheet: () => null }));
jest.mock("./reportSheet", () => {
  const { Pressable, Text } = jest.requireActual<typeof import("react-native")>("react-native");
  return { ReportSheet: ({ target, onSubmitted }: { target: ContentOptionsTarget | null; onSubmitted: (reason: string, target: ContentOptionsTarget) => void }) => target ? <Pressable accessibilityRole="button" onPress={() => onSubmitted("spam", target)}><Text>Submit spam</Text></Pressable> : null };
});
jest.mock("@/services/feed/feedFeedback.service", () => ({ sendFeedFeedbackAndHidePost: jest.fn() }));
jest.mock("@/store/auth.store", () => ({ useAuthStore: (selector: (state: object) => unknown) => selector({ user: { id: "viewer" } }) }));
jest.mock("@/store/toast.store", () => ({ showToast: jest.fn() }));
jest.mock("@/utils/requireAuth.util", () => ({ requireAuthAfterClosingModal: (_close: () => void, action: () => void) => action() }));

const target: ContentOptionsTarget = { targetType: "clip", targetId: "clip-1", authorId: "author" };
const sendFeedback = sendFeedFeedbackAndHidePost as jest.Mock;

beforeEach(() => {
  sendFeedback.mockReset();
  (showToast as jest.Mock).mockReset();
});

it("disables repeat feedback while pending and shows an error on failure", async () => {
  let rejectFeedback: (error: Error) => void = () => { throw new Error("Request not started"); };
  sendFeedback.mockImplementation(() => new Promise((_, reject) => { rejectFeedback = reject; }));
  const onClose = jest.fn();
  await render(<ContentOptionsSheet target={target} onClose={onClose} />);

  await fireEvent.press(screen.getByRole("button", { name: "Not interested in this post" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("button", { name: "Updating feed…" }).props.accessibilityState.disabled).toBe(true);
  expect(sendFeedback).toHaveBeenCalledTimes(1);

  rejectFeedback(new Error("offline"));
  await waitFor(() => expect(showToast).toHaveBeenCalledWith("Couldn't update your feed. Try again.", { tone: "error" }));
  await waitFor(() => expect(screen.getByRole("button", { name: "Not interested in this post" })).toBeTruthy());
});

it("sends spam feedback for the reported clip without closing the parent again", async () => {
  sendFeedback.mockResolvedValue(undefined);
  const onClose = jest.fn();
  const view = await render(<ContentOptionsSheet target={target} onClose={onClose} />);
  await fireEvent.press(screen.getByRole("button", { name: "Mark as spam" }));
  expect(onClose).toHaveBeenCalledTimes(1);
  await view.rerender(<ContentOptionsSheet target={null} onClose={onClose} />);

  await fireEvent.press(screen.getByRole("button", { name: "Submit spam" }));

  expect(sendFeedback).toHaveBeenCalledWith(expect.anything(), "clip-1", "not_interested");
  expect(onClose).toHaveBeenCalledTimes(1);
});
