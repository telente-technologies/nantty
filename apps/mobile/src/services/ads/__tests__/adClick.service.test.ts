import { Linking } from "react-native";
import * as WebBrowser from "expo-web-browser";

import { openSponsoredTarget } from "../adClick.service";
import { adEventsService } from "../adEvents.service";
import type { SponsoredPlacement } from "@/types";

jest.mock("expo-web-browser", () => ({ openBrowserAsync: jest.fn() }));
jest.mock("../adEvents.service", () => ({ adEventsService: { recordSponsoredClick: jest.fn() } }));
jest.mock("react-native", () => ({
  Platform: { OS: "ios" },
  Linking: { canOpenURL: jest.fn(), openURL: jest.fn() },
}));

const sponsored: SponsoredPlacement = {
  campaignId: "ad-1",
  label: "Sponsored",
  advertiserName: "Example",
  destination: { type: "url", url: "https://shop.example" },
};
const navigate = jest.fn();
const open = (ad: SponsoredPlacement) => openSponsoredTarget({
  sponsored: ad, placement: "feed", itemId: "item-1", target: { kind: "cta" }, navigation: { navigate },
});

beforeEach(() => {
  jest.resetAllMocks();
});

test("does not record a click for a missing destination or failed browser launch", async () => {
  await open({ ...sponsored, destination: undefined });
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
  jest.mocked(WebBrowser.openBrowserAsync).mockRejectedValueOnce(new Error("unavailable"));
  await open(sponsored);
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});

test("records an unsigned click only after the browser opens and leaves signed clicks to the redirect", async () => {
  jest.mocked(WebBrowser.openBrowserAsync).mockResolvedValue({ type: "dismiss" });
  await open(sponsored);
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
  await open({ ...sponsored, clickLinks: { cta: "https://api.example/ads/r/signed" } });
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
});

test("falls back to the store when a supported deep link fails to open", async () => {
  jest.mocked(Linking.canOpenURL).mockResolvedValue(true);
  jest.mocked(Linking.openURL).mockRejectedValueOnce(new Error("unavailable")).mockResolvedValueOnce(undefined);
  await open({
    ...sponsored,
    destination: { type: "app_store" },
    app: { appName: "Example", iosStoreUrl: "https://apps.apple.com/app/example/id1", androidStoreUrl: "", webFallbackUrl: "", iosDeepLink: "example://open", androidDeepLink: "" },
  });
  expect(Linking.openURL).toHaveBeenCalledTimes(2);
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
});

test("does not record a click when both install destinations fail", async () => {
  jest.mocked(Linking.canOpenURL).mockResolvedValue(true);
  jest.mocked(Linking.openURL).mockRejectedValue(new Error("unavailable"));
  await open({
    ...sponsored,
    destination: { type: "app_store" },
    app: { appName: "Example", iosStoreUrl: "https://apps.apple.com/app/example/id1", androidStoreUrl: "", webFallbackUrl: "", iosDeepLink: "example://open", androidDeepLink: "" },
  });
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});
