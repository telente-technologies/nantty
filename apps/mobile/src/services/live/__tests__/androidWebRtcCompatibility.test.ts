import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";

const kaleidoscope = dirname(require.resolve("react-native-webrtc-kaleidoscope/package.json"));
const livekit = dirname(require.resolve("@livekit/react-native-webrtc/package.json"));
const read = (root: string, path: string) => readFileSync(join(root, path), "utf8");

describe("Android camera processor compatibility", () => {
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
});
