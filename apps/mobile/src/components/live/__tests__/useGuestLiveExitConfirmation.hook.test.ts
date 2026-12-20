import { act, renderHook } from "@testing-library/react-native";
import type { NavigationAction } from "@react-navigation/native";
import { Alert } from "react-native";

import { showGuestLiveExitConfirmation, useGuestLiveExitConfirmation } from "../useGuestLiveExitConfirmation.hook";

describe("on-stage guest live exit", () => {
  afterEach(() => {
    jest.clearAllMocks();
    jest.restoreAllMocks();
  });

  it("preserves the seat on cancel and resumes the original back action only on confirmation", () => {
    const alert = jest.spyOn(Alert, "alert").mockImplementation(() => undefined);
    const dispatch = jest.fn();
    const confirming = { current: false };
    const action: NavigationAction = { type: "GO_BACK", source: "live-screen", target: "main-stack" };
    act(() => showGuestLiveExitConfirmation(confirming, dispatch, action));
    expect(dispatch).not.toHaveBeenCalled();
    expect(confirming.current).toBe(true);
    const cancel = alert.mock.calls.at(-1)![2]![0]!;
    act(() => cancel.onPress?.());
    expect(dispatch).not.toHaveBeenCalled();
    act(() => showGuestLiveExitConfirmation(confirming, dispatch, action));
    const confirm = alert.mock.calls.at(-1)![2]![1]!;
    act(() => confirm.onPress?.());
    expect(dispatch).toHaveBeenCalledTimes(1);
    expect(dispatch).toHaveBeenCalledWith(action);
  });

  it("enables the navigation guard only while the guest is on an active stage", () => {
    const dispatch = jest.fn();
    const enabledCalls: boolean[] = [];
    const usePreventRemoveHook: typeof import("@react-navigation/native").usePreventRemove = (enabled) => { enabledCalls.push(enabled); };
    const { rerender } = renderHook(({ enabled }) => useGuestLiveExitConfirmation(enabled, dispatch, usePreventRemoveHook), { initialProps: { enabled: true } });
    expect(enabledCalls.at(-1)).toBe(true);
    act(() => rerender({ enabled: false }));
    expect(enabledCalls.at(-1)).toBe(false);
  });
});
