import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react-native";
import { createElement, type ReactNode } from "react";

const mockRefresh = jest.fn();
const mockCreate = jest.fn();
const mockOpen = jest.fn();
const mockStepUp = jest.fn((action: (token: string) => Promise<unknown>) => action("single-use-proof"));

jest.mock("@/services/commerce/payoutOnboarding.service", () => ({
  payoutOnboardingService: {
    refreshPayoutDestinations: () => mockRefresh(),
    createPayoutDestinationLink: (token: string) => mockCreate(token),
    openPayoutDestinationPage: (link: unknown) => mockOpen(link),
  },
}));
jest.mock("@/components/wallet/stepUpSheet", () => ({
  StepUpCancelledError: class extends Error {},
  useStepUpPrompt: () => ({ withStepUp: mockStepUp, stepUpSheet: null }),
}));
jest.mock("@/components/ui/button", () => ({
  Button: ({ title, onPress }: { title: string; onPress: () => void }) => {
    const React = jest.requireActual<typeof import("react")>("react");
    const RN = jest.requireActual<typeof import("react-native")>("react-native");
    return React.createElement(RN.Pressable, { accessibilityRole: "button", onPress }, React.createElement(RN.Text, null, title));
  },
}));
jest.mock("@/components/ui/text", () => ({
  Text: ({ children }: { children: ReactNode }) => {
    const React = jest.requireActual<typeof import("react")>("react");
    const RN = jest.requireActual<typeof import("react-native")>("react-native");
    return React.createElement(RN.Text, null, children);
  },
}));
jest.mock("@/theme", () => ({ useTheme: () => ({ colors: { textMuted: "muted", error: "error" } }) }));

import { UsdPayoutDestination } from "./usdPayoutDestination";

it("uses step-up to open hosted enrollment and refreshes approval status", async () => {
  mockRefresh.mockReset().mockResolvedValueOnce({ status: "pending_review" }).mockResolvedValue({ status: "approved", accountLast4: "1234" });
  mockCreate.mockReset().mockResolvedValue({ url: "https://connect.bachs.io/setup" });
  mockOpen.mockReset().mockResolvedValue(undefined);
  mockStepUp.mockClear();
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
  const view = await render(createElement(QueryClientProvider, { client }, createElement(UsdPayoutDestination)));
  await waitFor(() => expect(screen.getByText("Status: pending review")).toBeTruthy());
  await act(async () => fireEvent.press(screen.getByRole("button", { name: "Add or change USD bank account" })));
  await waitFor(() => expect(mockOpen).toHaveBeenCalledWith({ url: "https://connect.bachs.io/setup" }));
  expect(mockStepUp).toHaveBeenCalledTimes(1);
  expect(mockCreate).toHaveBeenCalledWith("single-use-proof");
  await waitFor(() => expect(screen.getByText("Status: approved •••• 1234")).toBeTruthy());
  view.unmount();
  client.clear();
});

it("does not open a hosted link on an untrusted domain", async () => {
  mockRefresh.mockReset().mockResolvedValue({ status: "pending_review" });
  mockCreate.mockReset().mockResolvedValue({ url: "https://bachs.io.attacker.example/setup" });
  mockOpen.mockReset();
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
  const view = await render(createElement(QueryClientProvider, { client }, createElement(UsdPayoutDestination)));
  await act(async () => fireEvent.press(screen.getByRole("button", { name: "Add or change USD bank account" })));
  await waitFor(() => expect(screen.getByText("The secure bank setup link is invalid.")).toBeTruthy());
  expect(mockOpen).not.toHaveBeenCalled();
  view.unmount();
  client.clear();
});
