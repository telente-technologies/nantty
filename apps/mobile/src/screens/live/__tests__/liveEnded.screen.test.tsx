import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react-native";
import { createElement, type ReactNode } from "react";

import { liveService } from "@/services/live/live.service";

import { LiveEndedScreen } from "../liveEnded.screen";

let mockAccountId: string | null = "host-1";
jest.mock("@/store/auth.store", () => ({
  useAuthStore: (selector: (state: { user: { id: string } | null }) => unknown) => selector({ user: mockAccountId ? { id: mockAccountId } : null }),
}));

jest.mock("react-native-safe-area-context", () => ({ useSafeAreaInsets: () => ({ top: 0, bottom: 0, left: 0, right: 0 }) }));
jest.mock("@/components/ui/errorState", () => ({ ErrorState: () => null }));

describe("LiveEndedScreen", () => {
  afterEach(() => { mockAccountId = "host-1"; jest.restoreAllMocks(); });

  it.each(["live", "error", "ended"] as const)("shows recap only for a confirmed ended live (%s)", async (status) => {
    const fetchSession = jest.spyOn(liveService, "fetchLiveSessionById");
    if (status === "error") fetchSession.mockRejectedValue(new Error("unavailable"));
    else fetchSession.mockResolvedValue({ status, host: { id: "host-1", name: "Host", avatarUrl: null } } as never);
    jest.spyOn(liveService, "fetchSuggestedLives").mockResolvedValue([]);
    const analytics = jest.spyOn(liveService, "fetchLiveAnalytics").mockImplementation(() => new Promise(() => undefined));
    const donations = jest.spyOn(liveService, "fetchLiveCoinDonations").mockImplementation(() => new Promise(() => undefined));
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client: queryClient }, children);
    const rendered = await render(createElement(LiveEndedScreen, {
      navigation: { goBack: jest.fn(), replace: jest.fn() },
      route: { params: { liveId: "live-1", isHost: true } },
    } as never), { wrapper });
    const expected = status === "ended" ? "Live ended" : status === "live" ? "Live is still active" : "Live status unavailable";
    await waitFor(() => expect(screen.getByText(expected)).toBeTruthy());
    if (status === "ended") {
      await waitFor(() => expect(analytics).toHaveBeenCalledTimes(1));
      expect(donations).toHaveBeenCalledTimes(1);
      expect(screen.getByText("Your live recap")).toBeTruthy();
    } else {
      expect(screen.queryByText("Live ended")).toBeNull();
      expect(analytics).not.toHaveBeenCalled();
      expect(donations).not.toHaveBeenCalled();
      expect(screen.queryByText("Your live recap")).toBeNull();
    }
    await rendered.unmount();
    queryClient.clear();
  });
  it("does not load private recap data for a non-host even when navigation claims host", async () => {
    mockAccountId = "viewer-1";
    jest.spyOn(liveService, "fetchLiveSessionById").mockResolvedValue({ status: "ended", host: { id: "host-1", name: "Host", avatarUrl: null } } as never);
    jest.spyOn(liveService, "fetchSuggestedLives").mockResolvedValue([]);
    const analytics = jest.spyOn(liveService, "fetchLiveAnalytics");
    const donations = jest.spyOn(liveService, "fetchLiveCoinDonations");
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client: queryClient }, children);
    const rendered = await render(createElement(LiveEndedScreen, {
      navigation: { goBack: jest.fn(), replace: jest.fn() },
      route: { params: { liveId: "live-1", isHost: true } },
    } as never), { wrapper });
    await waitFor(() => expect(screen.getByText("Live ended")).toBeTruthy());
    expect(screen.queryByText("Your live recap")).toBeNull();
    expect(analytics).not.toHaveBeenCalled();
    expect(donations).not.toHaveBeenCalled();
    await rendered.unmount();
    queryClient.clear();
  });

});
