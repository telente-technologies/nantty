export function liveKitConnectOrigins(configuredUrl: string | undefined, allowInsecureWebSocket: boolean): string[] {
  if (!configuredUrl?.trim()) return [];
  try {
    const url = new URL(configuredUrl.trim());
    if (url.username || url.password || !url.hostname) return [];
    if (url.protocol !== "wss:" && !(allowInsecureWebSocket && url.protocol === "ws:")) return [];
    const httpProtocol = url.protocol === "wss:" ? "https:" : "http:";
    return [url.origin, httpProtocol + "//" + url.host];
  } catch {
    return [];
  }
}
