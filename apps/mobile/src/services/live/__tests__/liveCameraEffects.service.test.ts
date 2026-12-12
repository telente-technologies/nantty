const mockDevice: { os: "ios" | "android" | "web"; version: number | string; linked: boolean; previewOnly: boolean } = { os: "android", version: 34, linked: true, previewOnly: false };

jest.mock("react-native", () => ({ Platform: { get OS() { return mockDevice.os; }, get Version() { return mockDevice.version; } } }));
jest.mock("expo", () => ({ requireOptionalNativeModule: (name: string) => (mockDevice.linked && name === "RnWebrtcKaleidoscope" ? {} : null) }));
jest.mock("../liveKitRuntime.service", () => ({ isLiveVideoPreviewOnly: () => mockDevice.previewOnly }));

import { detectLiveCameraEffectsSupport, liveCameraEffectsSupportMessage } from "../liveCameraEffects.service";

const onDevice = (os: "ios" | "android" | "web", version: number | string, linked = true, previewOnly = false) => {
  Object.assign(mockDevice, { os, version, linked, previewOnly });
  return detectLiveCameraEffectsSupport();
};

describe("live camera effects support", () => {
  it("is available when the processor module is linked on a capable device", () => {
    expect(onDevice("android", 34)).toBe("supported");
    expect(onDevice("ios", "17.4")).toBe("supported");
    expect(liveCameraEffectsSupportMessage("supported")).toBeNull();
  });

  it("explains when the build or device can't run camera effects", () => {
    expect(onDevice("android", 34, false)).toBe("unsupportedDevice");
    expect(onDevice("android", 23)).toBe("unsupportedDevice");
    expect(onDevice("ios", "14.8")).toBe("unsupportedDevice");
    expect(onDevice("web", 0)).toBe("unsupportedDevice");
    expect(onDevice("ios", "17.4", true, true)).toBe("previewOnly");
    expect(liveCameraEffectsSupportMessage("unsupportedDevice")).toMatch(/aren't supported on this device/);
    expect(liveCameraEffectsSupportMessage("previewOnly")).toMatch(/installed Nantty app/);
  });
});
