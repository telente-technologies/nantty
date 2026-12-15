import * as WebBrowser from "expo-web-browser";
import type { NavigationProp, ParamListBase } from "@react-navigation/native";
import { Linking, Platform } from "react-native";

import { adEventsService } from "@/services/ads/adEvents.service";
import type { AdPlacement, AdPlatform, AdTapTarget, ID, SponsoredPlacement } from "@/types";
import { resolveAdTapAction } from "@/utils/adDestination.util";
import { showAlertWithButtons } from "@/utils/crossPlatformAlert.util";

export type AdNavigation = Pick<NavigationProp<ParamListBase>, "navigate">;

export const currentAdPlatform = (): AdPlatform => (Platform.OS === "ios" ? "ios" : Platform.OS === "android" ? "android" : "web");

function isSignedRedirect(sponsored: SponsoredPlacement, url: string): boolean {
  const links = sponsored.clickLinks;
  return Boolean(links && (links.cta === url || links.media === url || links.cards?.includes(url)));
}

function reportLaunchFailure(reason: "destination" | "browser" | "store" | "navigation") {
  console.error(`Ad destination unavailable: ${reason}`);
  showAlertWithButtons("Couldn't open this ad", "Please try again.", undefined, { intent: "link" });
}

export async function openSponsoredTarget(input: {
  readonly sponsored: SponsoredPlacement;
  readonly placement: AdPlacement;
  readonly itemId: ID;
  readonly target: AdTapTarget;
  readonly navigation: AdNavigation;
}): Promise<void> {
  const { sponsored, placement, itemId, target, navigation } = input;
  const cardIndex = target.kind === "card" ? target.index : undefined;
  let action: ReturnType<typeof resolveAdTapAction>;
  try {
    action = resolveAdTapAction(sponsored, target, currentAdPlatform());
  } catch {
    reportLaunchFailure("destination");
    return;
  }
  const recordClick = () => adEventsService.recordSponsoredClick(sponsored, placement, itemId, cardIndex);
  if (action.kind === "internal") {
    try {
      navigation.navigate(action.route, action.params);
    } catch {
      reportLaunchFailure("navigation");
      return;
    }
    recordClick();
    return;
  }
  if (action.kind === "external") {
    if (Platform.OS === "ios") {
      try {
        await Linking.openURL(action.url);
      } catch {
        reportLaunchFailure("browser");
        return;
      }
      if (!isSignedRedirect(sponsored, action.url)) recordClick();
      return;
    }
    let result: Awaited<ReturnType<typeof WebBrowser.openBrowserAsync>>;
    try {
      result = await WebBrowser.openBrowserAsync(action.url);
    } catch {
      reportLaunchFailure("browser");
      return;
    }
    if (result.type === "cancel") return;
    if (result.type !== "opened" && result.type !== "dismiss") {
      reportLaunchFailure("browser");
      return;
    }
    if (!isSignedRedirect(sponsored, action.url)) recordClick();
    return;
  }
  if (action.kind === "install") {
    if (action.deepLink && (await Linking.canOpenURL(action.deepLink).catch(() => false))) {
      const opened = await Linking.openURL(action.deepLink).then(() => true).catch(() => false);
      if (opened) {
        recordClick();
        return;
      }
    }
    try {
      await Linking.openURL(action.url);
    } catch {
      reportLaunchFailure("store");
      return;
    }
    if (!isSignedRedirect(sponsored, action.url)) recordClick();
    return;
  }
  reportLaunchFailure("destination");
}
