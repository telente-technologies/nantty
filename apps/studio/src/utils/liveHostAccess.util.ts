export function isLiveHost(viewerId: string | null | undefined, hostId: string | null | undefined): boolean {
  return typeof viewerId === "string" && viewerId.length > 0 && viewerId === hostId;
}
