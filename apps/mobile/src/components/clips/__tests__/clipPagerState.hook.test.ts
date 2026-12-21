import { act, renderHook } from "@testing-library/react-native";
import { AppState } from "react-native";

import type { ClipsPagerItem } from "@/screens/clips/clipsPagerItems.util";
import type { Clip } from "@/types";

import { useClipPagerState } from "../clipPagerState.hook";

jest.mock("@react-navigation/native", () => ({ useIsFocused: () => true }));
jest.mock("react-native-safe-area-context", () => ({ useSafeAreaFrame: () => ({ height: 900 }), useSafeAreaInsets: () => ({ bottom: 0 }) }));
jest.mock("@/screens/clips/clipsPrefetch.util", () => ({ prefetchUpcomingClipPosters: jest.fn() }));
jest.mock("@/services/ads/adEvents.service", () => ({ recordImpressionsForViewableSponsoredItems: jest.fn(), sponsoredImpressionViewabilityConfig: {} }));
jest.mock("@/services/clips/videoAudio.service", () => ({ claimAudioFocusForVideoPlayback: jest.fn() }));
jest.mock("@/store/videoAudio.store", () => ({
  useVideoAudioStore: (selector: (state: { isMuted: boolean; toggleMute: () => void }) => unknown) =>
    selector({ isMuted: true, toggleMute: jest.fn() }),
}));

const clip = (id: string) => ({ id } as Clip);
const pagerItem = (id: string, clipIndex: number): ClipsPagerItem => ({ kind: "clip", key: `clip-${id}`, clip: clip(id), clipIndex });

describe("useClipPagerState", () => {
  it("keeps playback on the remaining adjacent clip when the active clip is removed", async () => {
    Object.defineProperty(AppState, "currentState", { configurable: true, value: "active" });
    const initialItems = [pagerItem("first", 0), pagerItem("hidden", 1), pagerItem("remaining", 2)];
    const { result, rerender } = await renderHook(({ items }: { items: readonly ClipsPagerItem[] }) => useClipPagerState(items), {
      initialProps: { items: initialItems },
    });

    await act(async () => {
      result.current.keepActiveClipWhenPageHeightChanges(900);
      result.current.setActiveClipIndex(1);
    });
    expect(result.current.activeClipIndex).toBe(1);

    const remainingItems = [initialItems[0]!, initialItems[2]!];
    await act(async () => rerender({ items: remainingItems }));

    expect(result.current.activeClipIndex).toBe(1);
    expect(remainingItems[result.current.activeClipIndex]?.key).toBe("clip-remaining");
    expect(result.current.isPlaybackAllowed).toBe(true);
  });
});
