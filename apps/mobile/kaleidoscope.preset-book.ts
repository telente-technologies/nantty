import type { KaleidoscopePresetBook } from "react-native-webrtc-kaleidoscope";
import { homeLight } from "react-native-webrtc-kaleidoscope/images/home/home-light";
import { landscapeDark } from "react-native-webrtc-kaleidoscope/images/nature/landscape-dark";
import { officeDark } from "react-native-webrtc-kaleidoscope/images/office/office-dark";

export const liveBackgroundPresets = {
  blur: {
    name: "Blur",
    taxonomy: ["Effects", "Blur"],
    layers: [
      { id: "background", shader: "blur", target: "background", uniforms: { sigma: 6 } },
      { id: "host", shader: "direct", target: "subject" },
    ],
  },
  studio: {
    name: "Studio",
    taxonomy: ["Backgrounds", "Studio"],
    layers: [
      { id: "office-dark", shader: "image", source: officeDark },
      { id: "host", shader: "direct", target: "subject" },
    ],
  },
  home: {
    name: "Home",
    taxonomy: ["Backgrounds", "Home"],
    layers: [
      { id: "home-light", shader: "image", source: homeLight },
      { id: "host", shader: "direct", target: "subject" },
    ],
  },
  outdoors: {
    name: "Outdoors",
    taxonomy: ["Backgrounds", "Outdoors"],
    layers: [
      { id: "landscape-dark", shader: "image", source: landscapeDark },
      { id: "host", shader: "direct", target: "subject" },
    ],
  },
} as const satisfies KaleidoscopePresetBook;
