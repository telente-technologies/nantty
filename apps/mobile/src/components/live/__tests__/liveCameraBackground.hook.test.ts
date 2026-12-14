import { act, renderHook, waitFor } from "@testing-library/react-native";
import type { TrackReference } from "@livekit/react-native";

const mockBindings: { trackId: string; applied: string[] }[] = [];
let mockFailNextBind = false;

jest.mock("@/services/live/liveCameraEffects.service", () => ({
  detectLiveCameraEffectsSupport: () => "supported",
  liveCameraEffectsSupportMessage: () => null,
  bindLiveCameraEffects: async (track: { id: string }) => {
    if (mockFailNextBind) {
      mockFailNextBind = false;
      throw new Error("processor unavailable");
    }
    const binding = { trackId: track.id, applied: [] as string[] };
    mockBindings.push(binding);
    return { apply: (background: string) => binding.applied.push(background) };
  },
}));

import { useLiveCameraBackground } from "../media/liveCameraBackground.hook";

const cameraRef = (trackId: string) => ({ publication: { track: { mediaStreamTrack: { id: trackId } } } }) as unknown as TrackReference;

describe("useLiveCameraBackground", () => {
  beforeEach(() => {
    mockBindings.length = 0;
    mockFailNextBind = false;
  });

  it("applies the chosen background and re-applies it after the camera track changes", async () => {
    const { result, rerender } = await renderHook(({ camera }: { camera: TrackReference | undefined }) => useLiveCameraBackground(camera), { initialProps: { camera: cameraRef("front") } });
    expect(mockBindings).toHaveLength(0);
    await act(async () => result.current.choose("blur"));
    await waitFor(() => expect(mockBindings[0]).toEqual({ trackId: "front", applied: ["blur"] }));
    await rerender({ camera: cameraRef("back") });
    await waitFor(() => expect(mockBindings[1]).toEqual({ trackId: "back", applied: ["blur"] }));
    await act(async () => result.current.choose("none"));
    await waitFor(() => expect(mockBindings[1]?.applied).toEqual(["blur", "none"]));
    expect(result.current.error).toBeNull();
  });

  it("reports a failure and recovers on retry", async () => {
    mockFailNextBind = true;
    const camera = cameraRef("front");
    const { result } = await renderHook(() => useLiveCameraBackground(camera));
    await act(async () => result.current.choose("studio"));
    await waitFor(() => expect(result.current.error).toMatch(/Couldn't apply this background/));
    await act(async () => result.current.retry());
    await waitFor(() => expect(mockBindings[0]).toEqual({ trackId: "front", applied: ["studio"] }));
    expect(result.current.error).toBeNull();
  });
});
