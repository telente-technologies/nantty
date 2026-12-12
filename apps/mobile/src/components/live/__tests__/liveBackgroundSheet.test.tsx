import { cleanup, fireEvent, render } from "@testing-library/react-native";

jest.mock("@/components/ui/bottomSheet", () => {
  const React = jest.requireActual("react") as typeof import("react");
  const { View } = jest.requireActual("react-native") as typeof import("react-native");
  return { BottomSheet: ({ visible, children }: { visible: boolean; children: React.ReactNode }) => visible ? React.createElement(View, null, children) : null };
});
jest.mock("@/theme", () => ({
  useTheme: () => ({ colors: { textMuted: "#777", error: "#f00", text: "#111", onPrimary: "#fff" } }),
  makeThemedStyles: (factory: (colors: Record<string, string>) => unknown) => () => factory({ chip: "#eee", divider: "#ccc", primarySolid: "#00f", surface: "#fff", text: "#111", error: "#f00", onPrimary: "#fff", disabled: "#aaa", disabledText: "#555" }),
}));
jest.mock("@/services/live/liveCameraEffects.service", () => ({
  LIVE_CAMERA_BACKGROUNDS: [{ value: "none", label: "None" }, { value: "blur", label: "Blur" }, { value: "studio", label: "Studio" }],
}));

import type { LiveCameraBackgroundState } from "@/components/live/media/liveCameraBackground.hook";

import { LiveBackgroundSheet } from "../liveBackgroundSheet";

const state = (overrides: Partial<LiveCameraBackgroundState> = {}): LiveCameraBackgroundState => ({
  choice: "none", support: "supported", supportMessage: null, busy: false, error: null, hasCamera: true, choose: jest.fn(), retry: jest.fn(), ...overrides,
});

describe("LiveBackgroundSheet", () => {
  afterEach(cleanup);

  it("lets the host pick blur or a preset background", async () => {
    const background = state();
    const view = await render(<LiveBackgroundSheet visible background={background} onClose={jest.fn()} />);
    await fireEvent.press(view.getByRole("radio", { name: "Blur", includeHiddenElements: true }));
    expect(background.choose).toHaveBeenCalledWith("blur");
    expect(view.getByText("Changes apply to your camera before and during your live.")).toBeTruthy();
  });

  it("disables effects with a clear message where the device can't run them", async () => {
    const background = state({ support: "unsupportedDevice", supportMessage: "Camera backgrounds aren't supported on this device. Your live continues with your normal camera." });
    const view = await render(<LiveBackgroundSheet visible background={background} onClose={jest.fn()} />);
    expect(view.getByRole("radio", { name: "Studio", includeHiddenElements: true }).props.accessibilityState).toEqual({ selected: false, disabled: true });
    expect(view.getByText(/aren't supported on this device/)).toBeTruthy();
    expect(view.queryByText("Retry background")).toBeNull();
  });

  it("offers a retry when applying a background fails", async () => {
    const background = state({ choice: "studio", error: "Couldn't apply this background. Try again or choose another one." });
    const view = await render(<LiveBackgroundSheet visible background={background} onClose={jest.fn()} />);
    expect(view.getByText(/Couldn't apply this background/)).toBeTruthy();
    await fireEvent.press(view.getByRole("button", { name: "Retry background", includeHiddenElements: true }));
    expect(background.retry).toHaveBeenCalledTimes(1);
  });
});
