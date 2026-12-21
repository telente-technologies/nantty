import { QueryClient } from "@tanstack/react-query";

import { resolveSuggestedVideoStartState, suggestedVideoStartQueryFn } from "./suggestedVideosStart.util";

describe("suggested videos starting clip feedback", () => {
  it("continues the stream after hiding its starting clip and does not restore it on refetch", async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { gcTime: 0 } } });
    const queryKey = ["suggestedVideos", "start", "clip-1"];
    queryClient.setQueryData(queryKey, null);
    const fetchStart = jest.fn(async () => ({ id: "clip-1" }));
    const queryFn = suggestedVideoStartQueryFn(() => queryClient.getQueryData<{ id: string } | null>(queryKey), fetchStart);

    await expect(queryClient.fetchQuery({ queryKey, queryFn })).resolves.toBeNull();
    await queryClient.refetchQueries({ queryKey, exact: true, type: "all" });
    const state = resolveSuggestedVideoStartState({
      data: queryClient.getQueryData<{ id: string } | null>(queryKey),
      startClip: null,
      startIdIsValid: true,
      isError: false,
      isSuccess: true,
      canContinueWithoutStartClip: false,
    });

    expect(state).toEqual({ feedbackHidStartClip: true, startClipUnavailable: false, streamEnabled: true });
    expect(fetchStart).not.toHaveBeenCalled();
    queryClient.clear();
  });

  it("keeps unavailable states for invalid, failed, and non-video starting posts", () => {
    const unavailable = resolveSuggestedVideoStartState({
      data: { id: "post-1" },
      startClip: null,
      startIdIsValid: true,
      isError: false,
      isSuccess: true,
      canContinueWithoutStartClip: false,
    });
    const failed = resolveSuggestedVideoStartState({
      data: undefined,
      startClip: null,
      startIdIsValid: true,
      isError: true,
      isSuccess: false,
      canContinueWithoutStartClip: false,
    });
    const invalid = resolveSuggestedVideoStartState({
      data: undefined,
      startClip: null,
      startIdIsValid: false,
      isError: false,
      isSuccess: false,
      canContinueWithoutStartClip: false,
    });

    expect(unavailable.startClipUnavailable).toBe(true);
    expect(failed.startClipUnavailable).toBe(true);
    expect(invalid.startClipUnavailable).toBe(true);
  });
});
