import { Linking, Platform } from "react-native";
import * as WebBrowser from "expo-web-browser";

import { openSponsoredTarget } from "../adClick.service";
import { adEventsService } from "../adEvents.service";
import type { SponsoredPlacement } from "@/types";
import { showAlertWithButtons } from "@/utils/crossPlatformAlert.util";

jest.mock("expo-web-browser", () => ({ openBrowserAsync: jest.fn() }));
jest.mock("../adEvents.service", () => ({ adEventsService: { recordSponsoredClick: jest.fn() } }));
jest.mock("@/utils/crossPlatformAlert.util", () => ({ showAlertWithButtons: jest.fn() }));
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
let warningLog: jest.SpyInstance;
const open = (ad: SponsoredPlacement) => openSponsoredTarget({
  sponsored: ad, placement: "feed", itemId: "item-1", target: { kind: "cta" }, navigation: { navigate },
});

beforeEach(() => {
  jest.resetAllMocks();
  warningLog = jest.spyOn(console, "warn").mockImplementation(() => undefined);
  Object.defineProperty(Platform, "OS", { value: "ios", configurable: true });
});

afterEach(() => {
  warningLog.mockRestore();
});

test("shows feedback without recording a click for missing and invalid destinations", async () => {
  await open({ ...sponsored, destination: undefined });
  await open({ ...sponsored, destination: { type: "url", url: "javascript:alert(1)" } });
  await open({ ...sponsored, destination: undefined, ctaUrl: "https://example.com/products/%bad" });
  expect(showAlertWithButtons).toHaveBeenCalledTimes(3);
  expect(showAlertWithButtons).toHaveBeenCalledWith("Couldn't open this ad", "Please try again.", undefined, { intent: "link" });
  expect(warningLog).toHaveBeenCalledWith("Ad destination unavailable: destination");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});

test("shows safe feedback without recording a click when the browser fails", async () => {
  Object.defineProperty(Platform, "OS", { value: "android", configurable: true });
  jest.mocked(WebBrowser.openBrowserAsync).mockRejectedValueOnce(new Error("https://secret.example/token"));
  await open(sponsored);
  expect(showAlertWithButtons).toHaveBeenCalledTimes(1);
  expect(warningLog).toHaveBeenCalledWith("Ad destination unavailable: browser");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});

test("treats a web browser cancellation as no launch", async () => {
  jest.mocked(WebBrowser.openBrowserAsync).mockResolvedValue({ type: "cancel" });
  Object.defineProperty(Platform, "OS", { value: "web", configurable: true });
  await open(sponsored);
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
  expect(showAlertWithButtons).not.toHaveBeenCalled();
});

test("reports a locked browser without recording a click", async () => {
  Object.defineProperty(Platform, "OS", { value: "android", configurable: true });
  jest.mocked(WebBrowser.openBrowserAsync).mockResolvedValue({ type: "locked" });
  await open(sponsored);
  expect(showAlertWithButtons).toHaveBeenCalledTimes(1);
  expect(warningLog).toHaveBeenCalledWith("Ad destination unavailable: browser");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});

test("records an unsigned click only after the browser opens and leaves signed clicks to the redirect", async () => {
  Object.defineProperty(Platform, "OS", { value: "android", configurable: true });
  jest.mocked(WebBrowser.openBrowserAsync).mockResolvedValue({ type: "dismiss" });
  await open(sponsored);
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
  await open({ ...sponsored, clickLinks: { cta: "https://api.example/ads/r/signed" } });
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
});

test("records an iOS click after a successful handoff without waiting for browser dismissal", async () => {
  let completeHandoff!: () => void;
  jest.mocked(Linking.openURL).mockReturnValueOnce(new Promise<void>((resolve) => { completeHandoff = resolve; }));
  const opening = open(sponsored);
  expect(Linking.openURL).toHaveBeenCalledWith("https://shop.example");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
  completeHandoff();
  await opening;
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
  expect(WebBrowser.openBrowserAsync).not.toHaveBeenCalled();
});

test("reports a failed iOS handoff without recording a click", async () => {
  jest.mocked(Linking.openURL).mockRejectedValueOnce(new Error("https://secret.example/token"));
  await open(sponsored);
  expect(showAlertWithButtons).toHaveBeenCalledTimes(1);
  expect(warningLog).toHaveBeenCalledWith("Ad destination unavailable: browser");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});

test("leaves a successful signed iOS handoff to redirect accounting", async () => {
  jest.mocked(Linking.openURL).mockResolvedValueOnce(undefined);
  await open({ ...sponsored, clickLinks: { cta: "https://api.example/ads/r/signed" } });
  expect(Linking.openURL).toHaveBeenCalledWith("https://api.example/ads/r/signed");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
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
  expect(showAlertWithButtons).not.toHaveBeenCalled();
});

test("falls back to the store when the deep link capability check fails", async () => {
  jest.mocked(Linking.canOpenURL).mockRejectedValue(new Error("unavailable"));
  jest.mocked(Linking.openURL).mockResolvedValue(undefined);
  await open({
    ...sponsored,
    destination: { type: "app_store" },
    app: { appName: "Example", iosStoreUrl: "https://apps.apple.com/app/example/id1", androidStoreUrl: "", webFallbackUrl: "", iosDeepLink: "example://open", androidDeepLink: "" },
  });
  expect(Linking.openURL).toHaveBeenCalledTimes(1);
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
  expect(showAlertWithButtons).not.toHaveBeenCalled();
});

test("shows feedback and does not record a click when both install destinations fail", async () => {
  jest.mocked(Linking.canOpenURL).mockResolvedValue(true);
  jest.mocked(Linking.openURL).mockRejectedValue(new Error("unavailable"));
  await open({
    ...sponsored,
    destination: { type: "app_store" },
    app: { appName: "Example", iosStoreUrl: "https://apps.apple.com/app/example/id1", androidStoreUrl: "", webFallbackUrl: "", iosDeepLink: "example://open", androidDeepLink: "" },
  });
  expect(showAlertWithButtons).toHaveBeenCalledTimes(1);
  expect(warningLog).toHaveBeenCalledWith("Ad destination unavailable: store");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});

test("does not locally record a signed store fallback", async () => {
  jest.mocked(Linking.canOpenURL).mockResolvedValue(true);
  jest.mocked(Linking.openURL).mockRejectedValueOnce(new Error("unavailable")).mockResolvedValueOnce(undefined);
  await open({
    ...sponsored,
    destination: { type: "app_store" },
    clickLinks: { cta: "https://api.example/ads/r/signed" },
    app: { appName: "Example", iosStoreUrl: "https://apps.apple.com/app/example/id1", androidStoreUrl: "", webFallbackUrl: "", iosDeepLink: "example://open", androidDeepLink: "" },
  });
  expect(Linking.openURL).toHaveBeenLastCalledWith("https://api.example/ads/r/signed");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
  expect(showAlertWithButtons).not.toHaveBeenCalled();
});

test("records an opened app deep link once without visiting its signed store redirect", async () => {
  jest.mocked(Linking.canOpenURL).mockResolvedValue(true);
  jest.mocked(Linking.openURL).mockResolvedValue(undefined);
  await open({
    ...sponsored,
    destination: { type: "app_store" },
    clickLinks: { cta: "https://api.example/ads/r/signed" },
    app: { appName: "Example", iosStoreUrl: "https://apps.apple.com/app/example/id1", androidStoreUrl: "", webFallbackUrl: "", iosDeepLink: "example://open", androidDeepLink: "" },
  });
  expect(Linking.openURL).toHaveBeenCalledTimes(1);
  expect(Linking.openURL).toHaveBeenCalledWith("example://open");
  expect(adEventsService.recordSponsoredClick).toHaveBeenCalledTimes(1);
  expect(showAlertWithButtons).not.toHaveBeenCalled();
});

test("shows feedback when internal navigation fails", async () => {
  navigate.mockImplementationOnce(() => { throw new Error("sensitive navigation details"); });
  await open({ ...sponsored, destination: { type: "product", targetId: "product-1" } });
  expect(showAlertWithButtons).toHaveBeenCalledTimes(1);
  expect(warningLog).toHaveBeenCalledWith("Ad destination unavailable: navigation");
  expect(adEventsService.recordSponsoredClick).not.toHaveBeenCalled();
});
