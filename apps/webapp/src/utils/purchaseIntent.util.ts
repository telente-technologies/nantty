export interface PurchaseIntent {
  readonly packageId: string;
  readonly key: string;
  readonly reference?: string;
}

export function purchaseIntentStorageKey(userId: string): string {
  return `pending-coin-purchase:${userId}`;
}

export function parsePurchaseIntent(raw: string | null): PurchaseIntent | null {
  if (raw === null) return null;
  const value: unknown = JSON.parse(raw);
  if (!value || typeof value !== "object" ||
      !("packageId" in value) || typeof value.packageId !== "string" || !value.packageId ||
      !("key" in value) || typeof value.key !== "string" || !/^coins_[a-f0-9]{32}$/.test(value.key) ||
      ("reference" in value && (typeof value.reference !== "string" || !value.reference))) {
    throw new Error("Invalid saved purchase");
  }
  return { packageId: value.packageId, key: value.key,
    ...("reference" in value ? { reference: String(value.reference) } : {}) };
}

export function matchesPurchaseReference(raw: string | null, reference: string): boolean {
  return Boolean(reference && parsePurchaseIntent(raw)?.reference === reference);
}


export function canDiscardPurchase(raw: string | null, reference: string, status: string | undefined): boolean {
  return (status === "succeeded" || status === "failed") && matchesPurchaseReference(raw, reference);
}
