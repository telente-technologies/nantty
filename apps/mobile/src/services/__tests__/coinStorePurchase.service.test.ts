import type { Product, Purchase } from "expo-iap";

import type { CoinPackage } from "@/types/social.type";

import {
  CoinStorePurchaseCancelledError,
  fetchCoinStorePrices,
  purchaseCoinStoreProduct,
  restorePendingCoinStorePurchases,
} from "../money/coinStorePurchase.service";
import type { StoreBillingModule } from "../money/nativeStoreBilling.service";

const STORE_PRODUCT = "com.nantty.coins.small";

function coinPackage(storeProductId: string | null): CoinPackage {
  return {
    id: "package-small",
    coins: 100,
    price: { amountMinor: 150_000, currency: "NGN" },
    purchaseChannel: "store_iap",
    storeProductId,
  };
}

function fakeBilling(options: { readonly purchaseState?: Purchase["purchaseState"]; readonly hasReceipt?: boolean } = {}) {
  const updated: ((purchase: Purchase) => void)[] = [];
  const failed: ((error: { message: string; code: string }) => void)[] = [];
  const removed = jest.fn();
  const purchase = {
    id: "GPA.1234-5678-9012-34567",
    transactionId: "2000000123456789",
    productId: STORE_PRODUCT,
    purchaseToken: options.hasReceipt === false ? null : "store-signed-receipt",
    appAccountToken: "0199a3f2-0000-7000-8000-000000000001",
    obfuscatedAccountIdAndroid: "0199a3f2-0000-7000-8000-000000000001",
    store: "apple",
    purchaseState: options.purchaseState ?? "purchased",
  } as unknown as Purchase;
  const billing = {
    initConnection: jest.fn(async () => true),
    fetchProducts: jest.fn(async () => [{ id: STORE_PRODUCT, displayPrice: "₦1,500" } as Product]),
    purchaseUpdatedListener: jest.fn((listener: (purchase: Purchase) => void) => { updated.push(listener); return { remove: removed }; }),
    purchaseErrorListener: jest.fn((listener: (error: { message: string; code: string }) => void) => { failed.push(listener); return { remove: removed }; }),
    isUserCancelledError: jest.fn((error: { code: string }) => error.code === "user-cancelled"),
    requestPurchase: jest.fn(async () => {
      updated.forEach((listener) => listener({ ...purchase, purchaseState: "pending" } as Purchase));
      updated.forEach((listener) => listener(purchase));
      return null;
    }),
    finishTransaction: jest.fn(async () => undefined),
    getAvailablePurchases: jest.fn(async () => []),
  };
  return { billing: billing as unknown as StoreBillingModule, mocks: billing, updated, failed, removed, purchase };
}

describe("coin store purchases", () => {
  const storeApi = (redeemStoreReceipt = jest.fn(async () => ({ status: "succeeded", coins: 125 }))) => ({
    fetchCoinStoreRecoveryProducts: jest.fn(async () => ({ productIds: [STORE_PRODUCT] })),
    getCoinStoreAccountToken: jest.fn(async () => ({ appAccountToken: "0199a3f2-0000-7000-8000-000000000001", obfuscatedAccountId: "0199a3f2-0000-7000-8000-000000000001" })),
    redeemStoreReceipt,
  });
  it("loads localized store prices for distinct configured coin products", async () => {
    const { billing, mocks } = fakeBilling();
    const prices = await fetchCoinStorePrices(billing, [coinPackage(STORE_PRODUCT), coinPackage(STORE_PRODUCT), coinPackage(null)]);

    expect(mocks.fetchProducts).toHaveBeenCalledWith({ skus: [STORE_PRODUCT], type: "in-app" });
    expect(prices).toEqual({ [STORE_PRODUCT]: "₦1,500" });
  });

  it("sends the verified store receipt to Nantty before finishing the consumable purchase", async () => {
    const { billing, mocks, removed } = fakeBilling();
    const api = storeApi();

    await expect(purchaseCoinStoreProduct(billing, "ios", STORE_PRODUCT, api)).resolves.toEqual({ status: "succeeded", coins: 125 });

    expect(mocks.requestPurchase).toHaveBeenCalledWith({ type: "in-app", request: { apple: { sku: STORE_PRODUCT, appAccountToken: "0199a3f2-0000-7000-8000-000000000001" }, google: { skus: [STORE_PRODUCT], obfuscatedAccountId: "0199a3f2-0000-7000-8000-000000000001" } } });
    expect(api.redeemStoreReceipt).toHaveBeenCalledWith({
      platform: "ios",
      productId: STORE_PRODUCT,
      receipt: "store-signed-receipt",
      transactionId: "2000000123456789",
    });
    expect(mocks.finishTransaction).toHaveBeenCalledWith({ purchase: expect.objectContaining({ productId: STORE_PRODUCT }), isConsumable: true });
    expect(removed).toHaveBeenCalledTimes(2);
  });

  it("does not open a store purchase if the server cannot issue an account binding", async () => {
    const { billing, mocks } = fakeBilling();
    const api = storeApi();
    api.getCoinStoreAccountToken.mockRejectedValueOnce(new Error("account binding unavailable"));

    await expect(purchaseCoinStoreProduct(billing, "ios", STORE_PRODUCT, api)).rejects.toThrow("account binding unavailable");

    expect(mocks.requestPurchase).not.toHaveBeenCalled();
    expect(api.redeemStoreReceipt).not.toHaveBeenCalled();
    expect(mocks.finishTransaction).not.toHaveBeenCalled();
  });

  it.each(["pending", "failed"] as const)("does not finish a store transaction when server verification is %s", async (status) => {
    const { billing, mocks } = fakeBilling();
    const api = storeApi(jest.fn(async () => ({ status, coins: 0 })));

    await expect(purchaseCoinStoreProduct(billing, "android", STORE_PRODUCT, api)).resolves.toEqual({ status, coins: 0 });

    expect(mocks.finishTransaction).not.toHaveBeenCalled();
  });

  it("does not redeem or finish a purchase without the store receipt", async () => {
    const { billing, mocks } = fakeBilling({ hasReceipt: false });
    const api = storeApi(jest.fn());

    await expect(purchaseCoinStoreProduct(billing, "android", STORE_PRODUCT, api)).resolves.toEqual({ status: "failed", coins: 0 });

    expect(api.redeemStoreReceipt).not.toHaveBeenCalled();
    expect(mocks.finishTransaction).not.toHaveBeenCalled();
  });

  it("reports user cancellation without redeeming or acknowledging a purchase", async () => {
    const { billing, mocks, failed } = fakeBilling();
    mocks.requestPurchase.mockImplementationOnce(async () => {
      failed.forEach((listener) => listener({ message: "cancelled", code: "user-cancelled" }));
      return null;
    });
    const api = storeApi(jest.fn());

    await expect(purchaseCoinStoreProduct(billing, "ios", STORE_PRODUCT, api)).rejects.toBeInstanceOf(CoinStorePurchaseCancelledError);

    expect(api.redeemStoreReceipt).not.toHaveBeenCalled();
    expect(mocks.finishTransaction).not.toHaveBeenCalled();
  });

  it("removes listeners when the native purchase request itself fails", async () => {
    const { billing, mocks, removed } = fakeBilling();
    mocks.requestPurchase.mockRejectedValueOnce(new Error("store unavailable"));

    await expect(purchaseCoinStoreProduct(billing, "android", STORE_PRODUCT, storeApi())).rejects.toThrow("store unavailable");

    expect(removed).toHaveBeenCalledTimes(2);
  });

  it("times out when the native purchase bridge never settles", async () => {
    jest.useFakeTimers();
    const { billing, mocks, removed } = fakeBilling();
    mocks.requestPurchase.mockImplementationOnce(() => new Promise(() => undefined));
    const purchase = purchaseCoinStoreProduct(billing, "android", STORE_PRODUCT, storeApi());
    const result = expect(purchase).rejects.toThrow("The store did not confirm this purchase in time");

    await jest.advanceTimersByTimeAsync(5 * 60_000);
    await result;
    expect(removed).toHaveBeenCalledTimes(2);
    jest.useRealTimers();
  });

  it("restores only unfinished purchases bound to the signed-in Nantty account", async () => {
    const { billing, mocks, purchase } = fakeBilling();
    const own = { ...purchase, store: "google", obfuscatedAccountIdAndroid: "0199a3f2-0000-7000-8000-000000000001" } as Purchase;
    const other = { ...purchase, id: "other-order", store: "google", obfuscatedAccountIdAndroid: "0199a3f2-0000-7000-8000-000000000002" } as Purchase;
    mocks.getAvailablePurchases.mockResolvedValue([own, other]);
    const api = storeApi();

    await expect(restorePendingCoinStorePurchases(billing, "android", api)).resolves.toBe(125);

    expect(api.fetchCoinStoreRecoveryProducts).toHaveBeenCalledWith("android");
    expect(api.redeemStoreReceipt).toHaveBeenCalledTimes(1);
    expect(api.redeemStoreReceipt).toHaveBeenCalledWith({ platform: "android", productId: STORE_PRODUCT, receipt: "store-signed-receipt", transactionId: own.id });
    expect(mocks.finishTransaction).toHaveBeenCalledTimes(1);
    expect(mocks.finishTransaction).toHaveBeenCalledWith({ purchase: own, isConsumable: true });
  });
  it("recovers a historical SKU without the active catalog and leaves unknown SKUs unfinished", async () => {
    const { billing, mocks, purchase } = fakeBilling();
    const historical = { ...purchase, productId: "retired.coin.pack" } as Purchase;
    const unknown = { ...purchase, productId: "unrelated.product" } as Purchase;
    mocks.getAvailablePurchases.mockResolvedValue([historical, unknown]);
    const api = storeApi();
    api.fetchCoinStoreRecoveryProducts.mockResolvedValue({ productIds: ["retired.coin.pack"] });

    await expect(restorePendingCoinStorePurchases(billing, "ios", api)).resolves.toBe(125);
    expect(api.redeemStoreReceipt).toHaveBeenCalledTimes(1);
    expect(api.redeemStoreReceipt).toHaveBeenCalledWith(expect.objectContaining({ productId: "retired.coin.pack" }));
    expect(mocks.finishTransaction).toHaveBeenCalledTimes(1);
  });

  it("leaves purchases unfinished when the historical lookup fails", async () => {
    const { billing, mocks } = fakeBilling();
    const api = storeApi();
    api.fetchCoinStoreRecoveryProducts.mockRejectedValueOnce(new Error("lookup failed"));
    await expect(restorePendingCoinStorePurchases(billing, "ios", api)).rejects.toThrow("lookup failed");
    expect(api.redeemStoreReceipt).not.toHaveBeenCalled();
    expect(mocks.finishTransaction).not.toHaveBeenCalled();
  });

  it("continues recovering other transactions after a receipt fails", async () => {
    const { billing, mocks, purchase } = fakeBilling();
    const second = { ...purchase, id: "second", transactionId: "second" } as Purchase;
    mocks.getAvailablePurchases.mockResolvedValue([purchase, purchase, second] as never);
    const api = storeApi();
    api.redeemStoreReceipt.mockRejectedValueOnce(new Error("receipt unavailable"));
    await expect(restorePendingCoinStorePurchases(billing, "ios", api)).rejects.toThrow("receipt unavailable");
    expect(api.redeemStoreReceipt).toHaveBeenCalledTimes(2);
    expect(mocks.finishTransaction).toHaveBeenCalledTimes(1);
    expect(mocks.finishTransaction).toHaveBeenCalledWith({ purchase: second, isConsumable: true });
  });

  it("never restores an unbound purchase when the account token is empty", async () => {
    const { billing, mocks, purchase } = fakeBilling();
    mocks.getAvailablePurchases.mockResolvedValue([{ ...purchase, appAccountToken: "" }] as never);
    const api = storeApi();
    api.getCoinStoreAccountToken.mockResolvedValueOnce({ appAccountToken: "", obfuscatedAccountId: "" });
    await expect(restorePendingCoinStorePurchases(billing, "ios", api)).resolves.toBe(0);
    expect(api.redeemStoreReceipt).not.toHaveBeenCalled();
    expect(mocks.finishTransaction).not.toHaveBeenCalled();
  });

});
