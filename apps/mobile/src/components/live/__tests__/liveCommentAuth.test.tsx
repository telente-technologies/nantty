import { act, fireEvent, render, screen } from "@testing-library/react-native";
import { createElement } from "react";

import { LiveCommentBar } from "@/components/live/liveCommentBar";
import { sendLiveCommentWithAuth } from "@/components/live/liveCommentSend.util";
import { usePendingAuthIntentStore } from "@/store/pendingAuthIntent.store";

jest.mock("@/store/auth.store", () => ({ useAuthStore: { getState: () => ({ status: "signedOut" }) } }));
jest.mock("@/navigation/navigationRef", () => ({ rootNavigationRef: { isReady: () => false } }));
jest.mock("react-native-reanimated", () => {
  const { View } = jest.requireActual("react-native");
  return { __esModule: true, default: { View }, FadeIn: { duration: () => undefined }, useReducedMotion: () => true };
});

afterEach(() => {
  usePendingAuthIntentStore.getState().discardPendingIntent();
  usePendingAuthIntentStore.getState().closeSignInPrompt();
});

describe("live comment authentication", () => {
  it("clears the submitted draft only after the deferred send succeeds", async () => {
    const send = jest.fn().mockResolvedValue({});
    await render(createElement(LiveCommentBar, {
      onSend: (text: string, success: () => void) => sendLiveCommentWithAuth(text, send, success),
      onToggleReactions: jest.fn(),
    }));
    await fireEvent.changeText(screen.getByLabelText("Add comment"), "draft");
    await fireEvent.press(screen.getByLabelText("Send comment"));
    expect(screen.getByLabelText("Add comment").props.value).toBe("draft");
    expect(send).not.toHaveBeenCalled();
    const intent = usePendingAuthIntentStore.getState().takePendingIntent();
    await act(async () => { await intent?.action?.(); });
    expect(send).toHaveBeenCalledWith("draft");
    expect(screen.getByLabelText("Add comment").props.value).toBe("");
  });

  it("preserves edits on success and keeps the draft after cancellation or failure", async () => {
    const send = jest.fn().mockResolvedValueOnce({}).mockRejectedValueOnce(new Error("throttled"));
    await render(createElement(LiveCommentBar, {
      onSend: (text: string, success: () => void) => sendLiveCommentWithAuth(text, send, success),
      onToggleReactions: jest.fn(),
    }));
    await fireEvent.changeText(screen.getByLabelText("Add comment"), "first");
    await fireEvent.press(screen.getByLabelText("Send comment"));
    await fireEvent.changeText(screen.getByLabelText("Add comment"), "edited");
    const first = usePendingAuthIntentStore.getState().takePendingIntent();
    await act(async () => { await first?.action?.(); });
    expect(screen.getByLabelText("Add comment").props.value).toBe("edited");
    await fireEvent.press(screen.getByLabelText("Send comment"));
    usePendingAuthIntentStore.getState().discardPendingIntent();
    expect(usePendingAuthIntentStore.getState().takePendingIntent()).toBeNull();
    expect(send).toHaveBeenCalledTimes(1);
    expect(screen.getByLabelText("Add comment").props.value).toBe("edited");
    await fireEvent.press(screen.getByLabelText("Send comment"));
    const retry = usePendingAuthIntentStore.getState().takePendingIntent();
    await act(async () => { await retry?.action?.(); });
    expect(screen.getByLabelText("Add comment").props.value).toBe("edited");
    expect(send).toHaveBeenCalledTimes(2);
  });
});
