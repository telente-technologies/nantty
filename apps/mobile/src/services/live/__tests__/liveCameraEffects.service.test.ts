const loadEffects = async (platform: "ios" | "android" | "web", version: number | string, linked: boolean, previewOnly = false) => {
  jest.resetModules();
  jest.doMock("react-native", () => ({ Platform: { OS: platform, Version: version } }));
  jest.doMock("expo", () => ({ requireOptionalNativeModule: (name: string) => (linked && name === "RnWebrtcKaleidoscope" ? {} : null) }));
  jest.doMock("../liveKitRuntime.service", () => ({ isLiveVideoPreviewOnly: () => previewOnly }));
  return import("../liveCameraEffects.service");
};

describe("live camera effects support", () => {
  afterEach(() => jest.dontMock("react-native"));

  it("is available when the processor module is linked on a capable device", async () => {
    expect((await loadEffects("android", 34, true)).detectLiveCameraEffectsSupport()).toBe("supported");
    const effects = await loadEffects("ios", "17.4", true);
    expect(effects.detectLiveCameraEffectsSupport()).toBe("supported");
    expect(effects.liveCameraEffectsSupportMessage("supported")).toBeNull();
  });

  it("explains when the build or device can't run camera effects", async () => {
    expect((await loadEffects("android", 34, false)).detectLiveCameraEffectsSupport()).toBe("unsupportedDevice");
    expect((await loadEffects("android", 23, true)).detectLiveCameraEffectsSupport()).toBe("unsupportedDevice");
    expect((await loadEffects("ios", "14.8", true)).detectLiveCameraEffectsSupport()).toBe("unsupportedDevice");
    expect((await loadEffects("web", 0, true)).detectLiveCameraEffectsSupport()).toBe("unsupportedDevice");
    const preview = await loadEffects("ios", "17.4", true, true);
    expect(preview.detectLiveCameraEffectsSupport()).toBe("previewOnly");
    expect(preview.liveCameraEffectsSupportMessage("unsupportedDevice")).toMatch(/aren't supported on this device/);
    expect(preview.liveCameraEffectsSupportMessage("previewOnly")).toMatch(/installed Nantty app/);
  });
});
