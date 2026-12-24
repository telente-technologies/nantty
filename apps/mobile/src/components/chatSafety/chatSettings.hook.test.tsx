import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react-native";
import type { PropsWithChildren } from "react";

import { chatSafetyService } from "@/services/chat/chatSafety.service";
import type { ChatSettings } from "@/types";
import { useChatSettingsQuery, useUpdateChatSettingsMutation } from "./chatSettings.hook";

jest.mock("@/services/chat/chatSafety.service", () => ({
  chatSafetyService: { fetchChatSettings: jest.fn(), updateChatSettings: jest.fn() },
}));

it.each(["commentAudience", "messageRequestsFrom"] as const)("refetches %s after an ambiguous failure", async (field) => {
  const initial = { commentAudience: "everyone", messageRequestsFrom: "everyone" } as ChatSettings;
  const saved = { ...initial, [field]: "following" };
  jest.mocked(chatSafetyService.fetchChatSettings).mockResolvedValueOnce(initial).mockResolvedValueOnce(saved);
  jest.mocked(chatSafetyService.updateChatSettings).mockRejectedValueOnce(new Error("network"));
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity }, mutations: { gcTime: Infinity } } });
  const wrapper = ({ children }: PropsWithChildren) => <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  const { result } = await renderHook(() => ({ settings: useChatSettingsQuery(), update: useUpdateChatSettingsMutation() }), { wrapper });
  await waitFor(() => expect(result.current.settings.data).toEqual(initial));
  await act(() => result.current.update.mutate({ [field]: "following" }));
  await waitFor(() => expect(result.current.settings.data).toEqual(saved));
  expect(result.current.update.isError).toBe(true);
});
