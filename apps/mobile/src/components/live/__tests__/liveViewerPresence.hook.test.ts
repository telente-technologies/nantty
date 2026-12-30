import { renderHook } from "@testing-library/react-native";

import { liveGuestsService } from "@/services/live/liveGuests.service";
import { liveService } from "@/services/live/live.service";

import { useLiveViewerPresence } from "../liveViewerPresence.hook";

describe("live viewer presence", () => {
  afterEach(() => jest.restoreAllMocks());

  it("leaves the stage and viewer presence, but never ends the host's live", async () => {
    const join = jest.spyOn(liveService, "joinLiveSession").mockResolvedValue(undefined);
    const leave = jest.spyOn(liveService, "leaveLiveSession").mockResolvedValue(undefined);
    const leaveStage = jest.spyOn(liveGuestsService, "leaveStage").mockResolvedValue({} as never);
    const end = jest.spyOn(liveService, "endLiveSession").mockResolvedValue(undefined);
    const { rerender, unmount } = await renderHook(
      ({ guest }) => useLiveViewerPresence("live-1", true, false, guest, jest.fn()),
      { initialProps: { guest: false } },
    );
    await rerender({ guest: true });
    expect(leave).not.toHaveBeenCalled();
    expect(leaveStage).not.toHaveBeenCalled();
    await rerender({ guest: false });
    expect(leave).not.toHaveBeenCalled();
    expect(leaveStage).not.toHaveBeenCalled();
    await rerender({ guest: true });
    await unmount();
    expect(join).toHaveBeenCalledWith("live-1");
    expect(leaveStage).toHaveBeenCalledWith("live-1");
    expect(leave).toHaveBeenCalledWith("live-1");
    expect(end).not.toHaveBeenCalled();
  });

  it("does not leave the stage for viewers or end a live for hosts", async () => {
    jest.spyOn(liveService, "joinLiveSession").mockResolvedValue(undefined);
    const leave = jest.spyOn(liveService, "leaveLiveSession").mockResolvedValue(undefined);
    const leaveStage = jest.spyOn(liveGuestsService, "leaveStage").mockResolvedValue({} as never);
    const end = jest.spyOn(liveService, "endLiveSession").mockResolvedValue(undefined);
    const viewer = await renderHook(() => useLiveViewerPresence("live-1", true, false, false, jest.fn()));
    await viewer.unmount();
    const host = await renderHook(() => useLiveViewerPresence("live-1", true, true, false, jest.fn()));
    await host.unmount();
    expect(leave).toHaveBeenCalledTimes(1);
    expect(leaveStage).not.toHaveBeenCalled();
    expect(end).not.toHaveBeenCalled();
  });
});
