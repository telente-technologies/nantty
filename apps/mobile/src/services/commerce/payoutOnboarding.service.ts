import * as WebBrowser from "expo-web-browser";

import { apiConfig } from "@/config/api.config";
import type { PayoutBankInput, PayoutBusinessInput, PayoutDocumentLink, PayoutFees, PayoutIdentityInput, PayoutOnboardingState } from "@/types/payoutOnboarding.type";

import { api } from "../core/apiClient.service";

const base = "/api/v1/payments/payout-onboarding/me";

export const PAYOUT_DOCUMENT_RETURN_URL = "nantty://payouts/verification-return";

export const payoutOnboardingService = {
  fetchState: () => api.get<PayoutOnboardingState>(base),
  saveIdentity: (input: PayoutIdentityInput) => api.put<PayoutOnboardingState>(`${base}/identity`, input),
  saveBusiness: (input: PayoutBusinessInput) => api.put<PayoutOnboardingState>(`${base}/business`, input),
  saveBank: (input: PayoutBankInput, stepUpToken: string) => api.put<PayoutOnboardingState>(`${base}/bank`, input, { headers: { "X-Step-Up-Token": stepUpToken } }),
  retryAccountCreation: () => api.post<PayoutOnboardingState>(`${base}/retry`),
  createDocumentLink: () => api.post<PayoutDocumentLink>(`${base}/document-link`),
  createPayoutDestinationLink: (stepUpToken: string) => api.post<PayoutDocumentLink>(`${base}/payout-destination-link`, undefined, { headers: { "X-Step-Up-Token": stepUpToken } }),
  refreshPayoutDestinations: () => api.post<{ currency: string; status: string; accountLast4?: string }>(`${base}/payout-destinations/refresh`),
  fetchPayoutFees: () => api.get<PayoutFees>("/api/v1/payments/payout-fees"),
  openPayoutDestinationPage: async (link: PayoutDocumentLink): Promise<"returned" | "dismissed"> => {
    if (apiConfig.useMocks) return "returned";
    const result = await WebBrowser.openAuthSessionAsync(link.url, link.returnUrl);
    return result.type === "success" ? "returned" : "dismissed";
  },
  openSecureVerificationPage: async (link: PayoutDocumentLink): Promise<"returned" | "dismissed"> => {
    if (apiConfig.useMocks) {
      await api.post<PayoutOnboardingState>(`${base}/document-link/complete`);
      return "returned";
    }
    const result = await WebBrowser.openAuthSessionAsync(link.url, link.returnUrl);
    return result.type === "success" ? "returned" : "dismissed";
  },
};
