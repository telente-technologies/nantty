export interface CoinConversionIntent {
  readonly coins: number;
  readonly cashMinor: number;
  readonly key: string;
}

export function parseCoinConversionIntent(raw: string | null): CoinConversionIntent | null {
  if (raw === null) return null;
  const value: unknown = JSON.parse(raw);
  if (typeof value !== "object" || value === null ||
      !("coins" in value) || !Number.isSafeInteger(value.coins) || Number(value.coins) <= 0 ||
      !("cashMinor" in value) || !Number.isSafeInteger(value.cashMinor) || Number(value.cashMinor) <= 0 ||
      !("key" in value) || typeof value.key !== "string" || !/^[A-Za-z0-9_-]{8,128}$/.test(value.key)) {
    throw new Error("Invalid saved conversion");
  }
  return { coins: Number(value.coins), cashMinor: Number(value.cashMinor), key: value.key };
}
