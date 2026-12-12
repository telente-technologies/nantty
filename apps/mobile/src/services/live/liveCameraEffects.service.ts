import { requireOptionalNativeModule } from "expo";
import { Platform } from "react-native";
import type { LocalVideoTrack } from "livekit-client";

import { isLiveVideoPreviewOnly } from "./liveKitRuntime.service";

export type LiveCameraBackground = "none" | "blur" | "studio" | "home" | "outdoors";
export type LiveCameraEffectsSupport = "supported" | "previewOnly" | "unsupportedDevice";

export const LIVE_CAMERA_BACKGROUNDS: readonly { readonly value: LiveCameraBackground; readonly label: string }[] = [
  { value: "none", label: "None" },
  { value: "blur", label: "Blur" },
  { value: "studio", label: "Studio" },
  { value: "home", label: "Home" },
  { value: "outdoors", label: "Outdoors" },
];

const CAMERA_EFFECTS_NATIVE_MODULE = "RnWebrtcKaleidoscope";
const MINIMUM_ANDROID_API_LEVEL = 24;
const MINIMUM_IOS_MAJOR_VERSION = 15;

export interface LiveCameraEffectsBinding {
  apply(background: LiveCameraBackground): void;
}

export function detectLiveCameraEffectsSupport(): LiveCameraEffectsSupport {
  if (isLiveVideoPreviewOnly()) return "previewOnly";
  if (Platform.OS === "android" && Number(Platform.Version) < MINIMUM_ANDROID_API_LEVEL) return "unsupportedDevice";
  if (Platform.OS === "ios" && Number.parseInt(String(Platform.Version), 10) < MINIMUM_IOS_MAJOR_VERSION) return "unsupportedDevice";
  if (Platform.OS !== "android" && Platform.OS !== "ios") return "unsupportedDevice";
  try {
    return requireOptionalNativeModule(CAMERA_EFFECTS_NATIVE_MODULE) ? "supported" : "unsupportedDevice";
  } catch {
    return "unsupportedDevice";
  }
}

export function liveCameraEffectsSupportMessage(support: LiveCameraEffectsSupport): string | null {
  if (support === "previewOnly") return "Camera backgrounds work when you broadcast from the installed Nantty app.";
  if (support === "unsupportedDevice") return "Camera backgrounds aren't supported on this device. Your live continues with your normal camera.";
  return null;
}

export async function bindLiveCameraEffects(track: LocalVideoTrack["mediaStreamTrack"]): Promise<LiveCameraEffectsBinding> {
  const [{ bindKaleidoscope }, { liveBackgroundPresets }] = await Promise.all([import("react-native-webrtc-kaleidoscope"), import("../../../kaleidoscope.preset-book")]);
  const binding = bindKaleidoscope(track, { presets: liveBackgroundPresets });
  return { apply: (background) => binding.kaleidoscope(background === "none" ? null : background) };
}
