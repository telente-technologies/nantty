import { createElement, useState } from "react";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react-native";

import { LiveCommentBar } from "@/components/live/liveCommentBar";
import { PillComposer } from "@/components/ui/pillComposer";

jest.setTimeout(30_000);
jest.mock("react-native-reanimated", () => {
  const { View } = jest.requireActual("react-native");
  return { __esModule: true, default: { View }, FadeIn: { duration: () => undefined }, useReducedMotion: () => true };
});

function ControlledPill({ onSend, isSending }: { onSend: (text: string) => void; isSending: boolean }) {
  const [value, setValue] = useState("");
  return createElement(PillComposer, { value, onChangeText: setValue, onSend, isSending, placeholder: "Write", inputLabel: "Message", sendLabel: "Send message" });
}

describe("PillComposer", () => {
  test("send appears only for sendable content and swaps back when cleared", async () => {
    const onSend = jest.fn();
    await render(createElement(ControlledPill, { onSend, isSending: false }));
    const input = screen.getByLabelText("Message");
    expect(screen.queryByLabelText("Send message")).toBeNull();
    await fireEvent.changeText(input, "  \n​ ");
    expect(screen.queryByLabelText("Send message")).toBeNull();
    await fireEvent.changeText(input, "👍🏽");
    await fireEvent.press(screen.getByLabelText("Send message"));
    expect(onSend).toHaveBeenCalledWith("👍🏽");
    await fireEvent.changeText(input, "");
    expect(screen.queryByLabelText("Send message")).toBeNull();
  });

  test("send stays visible but inert while a send is in flight", async () => {
    const onSend = jest.fn();
    await render(createElement(ControlledPill, { onSend, isSending: true }));
    await fireEvent.changeText(screen.getByLabelText("Message"), "a");
    const send = screen.getByLabelText("Send message");
    expect(send.props.accessibilityState).toMatchObject({ disabled: true, busy: true });
    await fireEvent.press(send);
    expect(onSend).not.toHaveBeenCalled();
  });
});

describe("LiveCommentBar", () => {
  test("reactions button swaps to send for a lone emoji and back when cleared", async () => {
    const onSend = jest.fn((_text: string, onSuccess: () => void) => onSuccess());
    await render(createElement(LiveCommentBar, { onSend, onToggleReactions: jest.fn() }));
    const input = screen.getByLabelText("Add comment");
    expect(screen.getByLabelText("Reactions")).toBeTruthy();
    await fireEvent.changeText(input, "🔥");
    expect(screen.queryByLabelText("Reactions")).toBeNull();
    await fireEvent.press(screen.getByLabelText("Send comment"));
    expect(onSend).toHaveBeenCalledWith("🔥", expect.any(Function));
    expect(screen.getByLabelText("Reactions")).toBeTruthy();
  });

  test("keeps a per-viewer send cooldown visible and prevents submission", async () => {
    const onSend = jest.fn();
    await render(createElement(LiveCommentBar, {
      onSend,
      onToggleReactions: jest.fn(),
      nextCommentAt: new Date(Date.now() + 5_000).toISOString(),
    }));
    await fireEvent.changeText(screen.getByLabelText("Add comment"), "hello");
    const send = screen.getByLabelText("Send comment");
    expect(send.props.accessibilityState.disabled).toBe(true);
    await waitFor(() => expect(screen.getByText("5s")).toBeTruthy());
    await fireEvent.press(send);
    expect(onSend).not.toHaveBeenCalled();
  });

  test("preserves a rejected draft and starts a fresh countdown after an idle composer", async () => {
    let now = Date.now();
    jest.spyOn(Date, "now").mockImplementation(() => now);
    const onSend = jest.fn();
    const rendered = await render(createElement(LiveCommentBar, { onSend, onToggleReactions: jest.fn() }));
    await fireEvent.changeText(screen.getByLabelText("Add comment"), "draft");
    await fireEvent.press(screen.getByLabelText("Send comment"));
    expect(screen.getByLabelText("Add comment").props.value).toBe("draft");
    now += 60_000;
    await rendered.rerender(createElement(LiveCommentBar, { onSend, onToggleReactions: jest.fn(), nextCommentAt: new Date(now + 5_000).toISOString() }));
    await waitFor(() => expect(screen.getByText("5s")).toBeTruthy());
    expect(screen.getByLabelText("Send comment").props.accessibilityState.disabled).toBe(true);
    await act(async () => rendered.unmount());
    jest.restoreAllMocks();
  });

  test("offers coin donation without a virtual-gift action", async () => {
    await render(createElement(LiveCommentBar, {
      onSend: jest.fn(),
      onToggleReactions: jest.fn(),
      onPressTip: jest.fn(),
    }));
    expect(screen.getByLabelText("Donate coins to the host")).toBeTruthy();
    expect(screen.queryByLabelText("Send a gift")).toBeNull();
  });
});
