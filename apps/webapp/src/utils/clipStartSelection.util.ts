export function resolveClipStartId(clips: readonly { readonly id: string }[], requestedId: string | null): string | null {
  if (!requestedId) return null;
  return clips.some((clip) => clip.id === requestedId) ? requestedId : null;
}
