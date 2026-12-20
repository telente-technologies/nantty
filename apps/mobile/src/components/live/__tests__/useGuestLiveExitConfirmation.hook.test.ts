import { act, renderHook } from "@testing-library/react-native";
import type { NavigationAction } from "@react-navigation/native";
import { Alert } from "react-native";

jest.mock("@react-navigation/native", () => ({ usePreventRemove: jest.fn() }));

const mockUsePreventRemove = jest.requireMock("@react-navigation/native").usePreventRemove as jest.Mock;
const { useGuestLiveExitConfirmation } = require("../useGuestLiveExitConfirmation.hook") as typeof import("../useGuestLiveExitConfirmation.hook");

describe("on-stage guest live exit", () => {
  afterEach(() => {
    jest.clearAllMocks();
    jest.restoreAllMocks();
  });

  it("preserves the seat on cancel and resumes the original back action only on confirmation", () => {
    const alert = jest.spyOn(Alert, "alert").mockImplementation(() => undefined);
    const dispatch = jest.fn();
    renderHook(() => useGuestLiveExitConfirmation(true, dispatch));
    const callback = mockUsePreventRemove.mock.calls.at(-1)![1];
    const action: NavigationAction = { type: "GO_BACK", source: "live-screen", target: "main-stack" };
    act(() => callback({ data: { action } }));
    expect(dispatch).not.toHaveBeenCalled();
    const cancel = alert.mock.calls.at(-1)![2]![0]!;
    act(() => cancel.onPress?.());
    expect(dispatch).not.toHaveBeenCalled();
    act(() => callback({ data: { action } }));
    const confirm = alert.mock.calls.at(-1)![2]![1]!;
    act(() => confirm.onPress?.());
    expect(dispatch).toHaveBeenCalledTimes(1);
    expect(dispatch).toHaveBeenCalledWith(action);
  });

  it("enables the navigation guard only while the guest is on an active stage", () => {
    const dispatch = jest.fn();
    const { rerender } = renderHook(({ enabled }) => useGuestLiveExitConfirmation(enabled, dispatch), { initialProps: { enabled: true } });
    expect(mockUsePreventRemove.mock.calls.at(-1)![0]).toBe(true);
    act(() => rerender({ enabled: false }));
    expect(mockUsePreventRemove.mock.calls.at(-1)![0]).toBe(false);
  });
});
