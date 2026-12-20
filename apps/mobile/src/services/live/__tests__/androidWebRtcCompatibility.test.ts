import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";

const kaleidoscope = dirname(require.resolve("react-native-webrtc-kaleidoscope/package.json"));
const livekit = dirname(require.resolve("@livekit/react-native-webrtc/package.json"));
const read = (root: string, path: string) => readFileSync(join(root, path), "utf8");

describe("Live camera processor compatibility", () => {
  it("uses the processor types provided by the autolinked LiveKit fork", () => {
    const namespace = "io.livekit.reactnative.webrtc.videoEffects";
    const files = {
      "Registration.kt": ["ProcessorProvider"],
      "effects/CompositeFactory.kt": ["VideoFrameProcessor", "VideoFrameProcessorFactoryInterface"],
      "effects/TransformFactory.kt": ["VideoFrameProcessor", "VideoFrameProcessorFactoryInterface"],
    };

    for (const [file, types] of Object.entries(files)) {
      const source = read(kaleidoscope, `android/src/main/java/com/simiancraft/kaleidoscope/${file}`);
      for (const type of types) {
        expect(source).toContain(`import ${namespace}.${type}`);
        expect(read(livekit, `android/src/main/java/${namespace.replaceAll(".", "/")}/${type}.java`)).toContain(`package ${namespace};`);
      }
    }

    expect(read(kaleidoscope, "android/build.gradle")).toContain("compileOnly project(rnWebrtcProject)");
  });

  it("registers iOS processors against LiveKit's prefixed types and matching native modules", () => {
    const registration = read(kaleidoscope, "ios/KaleidoscopeModule/Registration.swift");
    const provider = read(livekit, "ios/RCTWebRTC/videoEffects/LKRNProcessorProvider.h");
    const processor = read(livekit, "ios/RCTWebRTC/videoEffects/LKRNVideoFrameProcessor.h");
    const webRtcModule = read(livekit, "ios/RCTWebRTC/LKRNWebRTCModule+RTCMediaStream.m");
    const mobileTrack = read(livekit, "src/MediaStreamTrack.ts");
    const kaleidoscopeModule = read(kaleidoscope, "ios/KaleidoscopeModule/KaleidoscopeModule.swift");
    const kaleidoscopeJs = read(kaleidoscope, "src/index.ts");
    const mobileService = readFileSync(join(__dirname, "../liveCameraEffects.service.ts"), "utf8");

    expect(registration).toContain("import livekit_react_native_webrtc");
    expect(registration).toContain('LKRNProcessorProvider.addProcessor(CompositeProcessor(), forName: "composite")');
    expect(provider).toContain("@interface LKRNProcessorProvider");
    expect(processor).toContain("@protocol LKRNVideoFrameProcessorDelegate");
    expect(read(kaleidoscope, "ios/KaleidoscopeModule/effects/TransformProcessor.swift")).toContain("LKRNVideoFrameProcessorDelegate");
    expect(read(kaleidoscope, "ios/KaleidoscopeModule/effects/CompositeProcessor.swift")).toContain("LKRNVideoFrameProcessorDelegate");
    expect(webRtcModule).toContain("mediaStreamTrackSetVideoEffects");
    expect(webRtcModule).toContain("[LKRNProcessorProvider getProcessor:name]");
    expect(mobileTrack).toContain("LKRNWebRTCModule");
    expect(kaleidoscopeModule).toContain('Name("RnWebrtcKaleidoscope")');
    expect(kaleidoscopeJs).toContain("'RnWebrtcKaleidoscope'");
    expect(mobileService).toContain('"RnWebrtcKaleidoscope"');
  });

  it("uses only the LiveKit WebRTC implementation", () => {
    const mobilePackage = JSON.parse(readFileSync(join(__dirname, "../../../../package.json"), "utf8")) as {
      dependencies: Record<string, string>;
    };

    expect(mobilePackage.dependencies["@livekit/react-native-webrtc"]).toBeDefined();
    expect(mobilePackage.dependencies["react-native-webrtc"]).toBeUndefined();
  });
});
