export interface CoinConversionIntent {
  readonly coins: number;
  readonly cashMinor: number;
  readonly key: string;
}

export function parseCoinConversionIntent(raw: string | null): CoinConversionIntent | null {
  if (raw === null) return null;
  const value: unknown = JSON.parse(raw);
  if (typeof value !== "object" || value === null ||
      !("coins" in value) || !Number.isSafeInteger(value.coins) || Number(value.coins) <= 0 || Number(value.coins) > 100_000_000 ||
      !("cashMinor" in value) || !Number.isSafeInteger(value.cashMinor) || Number(value.cashMinor) <= 0 ||
      !("key" in value) || typeof value.key !== "string" || !/^[A-Za-z0-9_-]{8,128}$/.test(value.key)) {
    throw new Error("Invalid saved conversion");
  }
  return { coins: Number(value.coins), cashMinor: Number(value.cashMinor), key: value.key };
}

export function isConfirmableConversionQuote(
  coins: number,
  quote: { readonly coins: number; readonly cash: { readonly amountMinor: number; readonly currency: string };
    readonly netPayable: { readonly amountMinor: number; readonly currency: string };
    readonly minimumPayout: { readonly amountMinor: number; readonly currency: string } }
): boolean {
  return Number.isSafeInteger(coins) && coins > 0 && coins <= 100_000_000 &&
    quote.coins === coins && Number.isSafeInteger(quote.cash.amountMinor) && quote.cash.amountMinor > 0 &&
    Number.isSafeInteger(quote.netPayable.amountMinor) && Number.isSafeInteger(quote.minimumPayout.amountMinor) &&
    quote.minimumPayout.amountMinor >= 0 && quote.netPayable.amountMinor > 0 &&
    quote.cash.currency === quote.netPayable.currency && quote.cash.currency === quote.minimumPayout.currency &&
    quote.netPayable.amountMinor >= quote.minimumPayout.amountMinor;
}
