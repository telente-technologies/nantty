import { cleanup, fireEvent, render } from "@testing-library/react-native";

jest.mock("@/components/ui/bottomSheet", () => {
  const React = jest.requireActual("react") as typeof import("react");
  const { View } = jest.requireActual("react-native") as typeof import("react-native");
  return { BottomSheet: ({ visible, children }: { visible: boolean; children: React.ReactNode }) => visible ? React.createElement(View, null, children) : null };
});
jest.mock("@/theme", () => ({
  useTheme: () => ({ colors: { textMuted: "#777", error: "#f00" } }),
  makeThemedStyles: (factory: (colors: Record<string, string>) => unknown) => () => factory({ surface: "#fff", chip: "#eee", text: "#111", error: "#f00", primarySolid: "#00f", onPrimary: "#fff", disabled: "#aaa", disabledText: "#555", divider: "#ccc" }),
}));

import { LiveEndSheet } from "../liveEndSheet";

describe("LiveEndSheet", () => {
  afterEach(cleanup);

  it("shows the failure with a retry and allows the host to keep streaming", async () => {
    const onEnd = jest.fn();
    const onClose = jest.fn();
    const view = await render(<LiveEndSheet visible startedAt={null} viewers={42} loading={false} error onEnd={onEnd} onClose={onClose} />);
    expect(view.getByText("Duration: Unavailable · 42 watching")).toBeTruthy();
    expect(view.getByText("Couldn't end your live. Check your connection and try again.")).toBeTruthy();
    await fireEvent.press(view.getByRole("button", { name: "End live", includeHiddenElements: true }));
    await fireEvent.press(view.getByRole("button", { name: "Keep streaming", includeHiddenElements: true }));
    expect(onEnd).toHaveBeenCalledTimes(1);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("prevents closing or submitting again while ending", async () => {
    const onEnd = jest.fn();
    const onClose = jest.fn();
    const view = await render(<LiveEndSheet visible startedAt={null} viewers={0} loading={false} error={false} onEnd={onEnd} onClose={onClose} />);
    await fireEvent.press(view.getByRole("button", { name: "End live", includeHiddenElements: true }));
    expect(onEnd).toHaveBeenCalledTimes(1);

    await view.rerender(<LiveEndSheet visible startedAt={null} viewers={0} loading error={false} onEnd={onEnd} onClose={onClose} />);
    const endButton = view.getByRole("button", { name: "End live", includeHiddenElements: true });
    const keepStreamingButton = view.getByRole("button", { name: "Keep streaming", includeHiddenElements: true });
    expect(endButton.props.accessibilityState).toEqual({ disabled: true, busy: true });
    expect(keepStreamingButton.props.accessibilityState.disabled).toBe(true);
    await fireEvent.press(endButton);
    await fireEvent.press(keepStreamingButton);
    expect(onEnd).toHaveBeenCalledTimes(1);
    expect(onClose).not.toHaveBeenCalled();
  });
});
