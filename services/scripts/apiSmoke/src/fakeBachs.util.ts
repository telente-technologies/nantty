import { stepUpUser, type UserActor } from "./actors.util.js";
import { callApi, describeResponse, waitFor, type ApiResponse } from "./apiClient.util.js";
import { bankAccountNumberFor, psql } from "./commerceFixtures.util.js";

const fakeBachsUrl = process.env["SMOKE_FAKE_BACHS_URL"] ?? "http://127.0.0.1:18998";

interface SignedWebhook {
  readonly body: string;
  readonly headers: Readonly<Record<string, string>>;
}

async function controlFake(path: string): Promise<any> {
  const response = await fetch(`${fakeBachsUrl}${path}`, { method: "POST" });
  if (response.status !== 200) throw new Error(`fake Bachs ${path} ${response.status}: ${await response.text()}`);
  return response.json();
}

export function deliverBachsWebhook(signed: SignedWebhook, signature?: string): Promise<ApiResponse> {
  const headers: Record<string, string> = { "content-type": "application/json" };
  for (const [name, value] of Object.entries(signed.headers)) headers[name.toLowerCase()] = value;
  if (signature !== undefined) {
    headers["x-bachs-signature"] = signature;
    delete headers["x-bachs-signature-v2"];
  }
  return callApi("POST", "/webhooks/bachs", { rawBody: signed.body, headers, idempotent: false });
}

async function deliverOrThrow(signed: SignedWebhook): Promise<void> {
  const delivered = await deliverBachsWebhook(signed);
  if (delivered.status !== 200) throw new Error(`webhook delivery: ${describeResponse(delivered)}`);
}

export async function signFunding(nuban: string, amountMinor: number, reference: string, hintMinor = 0): Promise<SignedWebhook> {
  return controlFake(`/__smoke/wallets/${nuban}/fund?amount=${amountMinor}&reference=${encodeURIComponent(reference)}&hint=${hintMinor}`);
}

export async function fundWallet(nuban: string, amountMinor: number, reference: string): Promise<void> {
  await deliverOrThrow(await signFunding(nuban, amountMinor, reference));
}

export function signCardCompletion(reference: string, feeMinor = 0): Promise<SignedWebhook> {
  return controlFake(`/__smoke/charges/${encodeURIComponent(reference)}/complete?fee=${feeMinor}&amount=0&card=good`);
}

export async function payCardCheckout(reference: string, feeMinor = 0, amountOverrideMinor = 0, card: "good" | "decline" = "good"): Promise<void> {
  await deliverOrThrow(await controlFake(`/__smoke/charges/${encodeURIComponent(reference)}/complete?fee=${feeMinor}&amount=${amountOverrideMinor}&card=${card}`));
}

export function payCheckoutThroughProvider(reference: string, feeMinor = 0, card: "good" | "decline" = "good"): Promise<void> {
  return payCardCheckout(reference, feeMinor, 0, card);
}

export function settleTransferThroughProvider(reference: string, status: "success" | "failed" = "success"): Promise<void> {
  return finishTransfer(reference, status === "success" ? "successful" : "failed");
}

export interface ProviderTransfer {
  readonly Id: string;
  readonly Reference: string;
  readonly Kind: string;
  readonly Status: string;
  readonly Source: string;
  readonly Leg: string;
  readonly AmountMinor: number;
}

export async function readProviderState(): Promise<{ readonly charges: number; readonly transfers: ProviderTransfer[] | null; readonly refunds: Array<Record<string, unknown>> | null; readonly requests: string[] }> {
  return (await fetch(`${fakeBachsUrl}/__smoke/state`)).json() as never;
}

export function providerPayout(state: Awaited<ReturnType<typeof readProviderState>>, reference: string): ProviderTransfer | undefined {
  return (state.transfers ?? []).find((transfer) => transfer.Kind === "payout" && transfer.Reference === reference);
}

export function isOpenProviderTransfer(transfer: ProviderTransfer): boolean {
  return transfer.Kind === "payout" && (transfer.Status === "pending" || transfer.Status === "processing");
}

export async function finishTransfer(reference: string, outcome: "successful" | "failed" = "successful"): Promise<void> {
  await deliverOrThrow(await controlFake(`/__smoke/transfers/${encodeURIComponent(reference)}/${outcome}`));
}

export function readFakeBachsState(): ReturnType<typeof readProviderState> {
  return readProviderState();
}

export function userStepUp(user: UserActor): Promise<string> {
  return stepUpUser(user);
}

export async function verifyNigerianUserToLevelOne(user: UserActor): Promise<{ accountNumber: string }> {
  await callApi("PATCH", "/api/v1/users/me/preferences", { token: user.accessToken, body: { countryCode: "NG" } });
  const accountNumber = bankAccountNumberFor(user.accountId);
  const identity = await callApi("PUT", "/api/v1/payments/payout-onboarding/me/identity?role=seller", { token: user.accessToken, body: { legalName: "Temitope Adeyemi", dateOfBirth: "1994-02-03", addressLine1: "4 Allen Avenue", city: "Ikeja", state: "Lagos", idType: "bvn", idNumber: "22212345678", registeredBusiness: false } });
  if (identity.status >= 300) throw new Error(`identity: ${describeResponse(identity)}`);
  const resolved = await callApi("POST", "/api/v1/payments/payout-onboarding/me/resolve", { token: user.accessToken, body: { bankCode: "058", accountNumber } });
  const bank = await callApi("PUT", "/api/v1/payments/payout-onboarding/me/bank", { token: user.accessToken, headers: { "x-step-up-token": await userStepUp(user) }, body: { bankCode: "058", bankName: "Guaranty Trust Bank", accountNumber, resolvedAccountName: resolved.body?.accountName ?? "Temitope Adeyemi" } });
  if (bank.status >= 300) throw new Error(`bank: ${describeResponse(bank)}`);
  const started = await callApi("POST", "/api/v1/payments/payout-onboarding/me/bank-validation", { token: user.accessToken });
  if (started.status !== 202 || typeof started.body?.verificationUrl !== "string") throw new Error(`payout verification: ${describeResponse(started)}`);
  const verified = await waitFor(async () => {
    const state = await callApi("GET", "/api/v1/payments/payout-onboarding/me/bank-validation", { token: user.accessToken });
    return state.body?.status === "verified" ? state : undefined;
  }, 30_000, 1000);
  if (verified === undefined) throw new Error("payout verification never completed");
  const level = await waitFor(async () => {
    const view = await callApi("GET", "/api/v1/payments/verification/me", { token: user.accessToken });
    return view.body?.level >= 1 ? view : undefined;
  }, 90_000, 2000);
  if (level === undefined) throw new Error("user never reached L1");
  const wallet = await callApi("POST", "/api/v1/payments/wallet/me/activate", { token: user.accessToken });
  if (wallet.status !== 201) throw new Error(`wallet: ${describeResponse(wallet)}`);
  return { accountNumber: wallet.body.wallet.accountNumber };
}

export async function readWallet(user: UserActor): Promise<{ availableMinor: number; depositHoldMinor: number; escrowLockedMinor: number; outgoingMinor: number; reservedPayoutMinor: number; debtMinor: number }> {
  const view = await callApi("GET", "/api/v1/payments/wallet/me", { token: user.accessToken });
  if (view.status !== 200) throw new Error(`wallet view: ${describeResponse(view)}`);
  return view.body.balances ?? { availableMinor: 0, depositHoldMinor: 0, escrowLockedMinor: 0, outgoingMinor: 0, reservedPayoutMinor: 0, debtMinor: 0 };
}

export async function settleCardPaymentsFor(orderIds: readonly string[], timeoutMs = 90_000): Promise<void> {
  for (const orderId of orderIds) {
    const funded = await waitFor(async () => (psql(`select wallet_funded_at is not null from escrow.escrows where order_id = '${orderId}'`)[0]?.[0] === "t" ? true : undefined), timeoutMs, 1000);
    if (funded === undefined) throw new Error(`the card payment for ${orderId} never reached the buyer's wallet`);
  }
}
