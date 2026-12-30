import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react-native";
import { createElement, type ReactNode } from "react";

import { liveService } from "@/services/live/live.service";
import { ApiError } from "@/errors/api.error";

import { useLiveSessionWithActions } from "../liveSession.hook";

jest.mock("@/utils/requireAuth.util", () => ({ requireAuthThen: (action: () => void) => action() }));
jest.mock("@/store/auth.store", () => ({ useAuthStore: (select: (state: unknown) => unknown) => select({ user: { id: "viewer-1" } }) }));

describe("useLiveSessionWithActions live comment history", () => {
  afterEach(() => jest.restoreAllMocks());

  it("loads older cursor pages on demand and merges them with latest polling rows", async () => {
    const fetchPage = jest.spyOn(liveService, "fetchLiveComments")
      .mockResolvedValueOnce({ data: [comment("c30")], nextCursor: "cursor-30" })
      .mockResolvedValueOnce({ data: [comment("c29")], nextCursor: "cursor-29" })
      .mockResolvedValueOnce({ data: [comment("c28")], nextCursor: null })
      .mockResolvedValueOnce({ data: [comment("c31"), comment("c30")], nextCursor: "cursor-30" });
    jest.spyOn(liveService, "fetchLiveSessionById").mockResolvedValue({} as never);
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity } } });
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client: queryClient }, children);
    const { result, unmount } = await renderHook(() => useLiveSessionWithActions("live-1", true), { wrapper });

    await waitFor(() => expect(result.current.comments.canLoadOlder).toBe(true));
    await act(async () => { result.current.comments.loadOlder(); await Promise.resolve(); });
    await waitFor(() => expect(fetchPage).toHaveBeenNthCalledWith(2, "live-1", "cursor-30"));
    await waitFor(() => expect(result.current.comments.data.data.map((item) => item.id)).toEqual(["c30", "c29"]));

    await act(async () => { result.current.comments.loadOlder(); await Promise.resolve(); });
    await waitFor(() => expect(fetchPage).toHaveBeenNthCalledWith(3, "live-1", "cursor-29"));
    await waitFor(() => expect(result.current.comments.data.data.map((item) => item.id)).toEqual(["c30", "c29", "c28"]));

    await act(async () => {
      await queryClient.invalidateQueries({ queryKey: ["live-comments", "live-1"], exact: true });
    });
    expect(fetchPage).toHaveBeenCalledTimes(4);
    expect(fetchPage.mock.calls[3]).toEqual(["live-1"]);
    await waitFor(() => expect(result.current.comments.data.data.map((item) => item.id)).toEqual(["c31", "c30", "c29", "c28"]));

    await unmount();
    queryClient.clear();
  });

  it("keeps a successful send cooldown after reconnecting to the same live", async () => {
    const deadline = new Date(Date.now() + 20_000).toISOString();
    jest.spyOn(liveService, "fetchLiveSessionById").mockResolvedValue({} as never);
    jest.spyOn(liveService, "sendCommentToLive").mockResolvedValue({ ...comment("sent"), nextCommentAt: deadline });
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client: queryClient }, children);
    const first = await renderHook(() => useLiveSessionWithActions("live-1", false), { wrapper });
    await act(async () => { await first.result.current.sendComment.mutateAsync("hello"); });
    await waitFor(() => expect(first.result.current.nextCommentAt).toBe(deadline));
    await first.unmount();
    const second = await renderHook(() => useLiveSessionWithActions("live-1", false), { wrapper });
    await waitFor(() => expect(second.result.current.nextCommentAt).toBe(deadline));
    await second.unmount();
    queryClient.clear();
  });

  it("uses a 429 retry deadline and preserves it when a shorter retry arrives", async () => {
    const now = Date.now();
    jest.spyOn(Date, "now").mockReturnValue(now);
    jest.spyOn(liveService, "fetchLiveSessionById").mockResolvedValue({} as never);
    jest.spyOn(liveService, "sendCommentToLive")
      .mockRejectedValueOnce(new ApiError(429, "Slow down", "SLOW_MODE", undefined, { retryAfterSeconds: 12 }, { retryAfterSeconds: 3 }))
      .mockRejectedValueOnce(new ApiError(429, "Rate limited", "RATE_LIMITED", undefined, { retryAfterSeconds: 3 }, { retryAfterSeconds: 12 }));
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrapper = ({ children }: { children: ReactNode }) => createElement(QueryClientProvider, { client: queryClient }, children);
    const { result, unmount } = await renderHook(() => useLiveSessionWithActions("live-1", false), { wrapper });
    await act(async () => { await result.current.sendComment.mutateAsync("hello").catch(() => undefined); });
    await waitFor(() => expect(result.current.nextCommentAt).toBe(new Date(now + 12_000).toISOString()));
    await act(async () => { await result.current.sendComment.mutateAsync("hello").catch(() => undefined); });
    expect(result.current.nextCommentAt).toBe(new Date(now + 12_000).toISOString());
    await unmount();
    queryClient.clear();
  });
});

function comment(id: string) {
  return {
    id,
    author: { id: "viewer-1", name: "Viewer", username: "viewer", avatarUrl: null, verified: false },
    text: id,
    kind: "comment" as const,
  };
}
