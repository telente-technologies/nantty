import { requireAuthThen } from "@/utils/requireAuth.util";

export function sendLiveCommentWithAuth(text: string, send: (text: string) => Promise<unknown>, onSuccess: () => void): void {
  requireAuthThen(async () => {
    try {
      await send(text);
      onSuccess();
    } catch {
      return;
    }
  }, undefined, "comment on lives");
}
