export function suggestedVideoStartQueryFn<T>(getCachedStart: () => T | null | undefined, fetchStart: () => Promise<T>) {
  return () => getCachedStart() === null ? Promise.resolve(null) : fetchStart();
}

export function resolveSuggestedVideoStartState<T>({
  data,
  startClip,
  startIdIsValid,
  isError,
  isSuccess,
  canContinueWithoutStartClip,
}: {
  readonly data: T | null | undefined;
  readonly startClip: T | null;
  readonly startIdIsValid: boolean;
  readonly isError: boolean;
  readonly isSuccess: boolean;
  readonly canContinueWithoutStartClip: boolean;
}) {
  const feedbackHidStartClip = data === null && isSuccess;
  return {
    feedbackHidStartClip,
    startClipUnavailable: !startIdIsValid || isError || (isSuccess && startClip === null && !feedbackHidStartClip),
    streamEnabled: startClip !== null || feedbackHidStartClip || canContinueWithoutStartClip,
  };
}
