export function removeMatchingTransferIntent(storage: Pick<Storage, "getItem" | "removeItem">, key: string, idempotencyKey: string): boolean {
  try {
    const raw = storage.getItem(key);
    if (raw === null) return true;
    const saved: unknown = JSON.parse(raw);
    if (typeof saved !== "object" || saved === null || !("idempotencyKey" in saved) || typeof saved.idempotencyKey !== "string") return false;
    if (saved.idempotencyKey === idempotencyKey) storage.removeItem(key);
    return true;
  } catch {
    return false;
  }
}
