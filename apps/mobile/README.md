# Nantty mobile

## Live camera backgrounds

Kaleidoscope 2.8.8 documents support for LiveKit, but its Android processor imports use `com.oney.WebRTCModule.videoEffects` and its iOS code uses the unprefixed processor symbols. The installed `@livekit/react-native-webrtc` 150.2.0 exposes the Android types under `io.livekit.reactnative.webrtc.videoEffects` and the iOS types as `LKRNProcessorProvider` and `LKRNVideoFrameProcessorDelegate`. The pnpm patch maps both platforms to the types supplied by the single autolinked LiveKit implementation. Its MediaPipe segmentation and processor registry remain enabled. Kaleidoscope's Expo module name `RnWebrtcKaleidoscope` matches its JavaScript binding, and the LiveKit track API calls the matching native `mediaStreamTrackSetVideoEffects` method. Re-evaluate the patch when either package changes. Do not install the standard `react-native-webrtc` alongside the LiveKit fork.

On implementation commit `06af87d94097056ba7593a4edfe86906b8487d14`, the GitHub-hosted [Android APK workflow](https://github.com/telente-technologies/nantty/actions/runs/49315443919) passed frozen dependency installation, TypeScript, clean Expo Android prebuild, release compilation, and APK artifact upload. The originally failing `:react-native-webrtc-kaleidoscope:compileReleaseKotlin` task compiled as part of the release build.

The GitHub-hosted [iOS Simulator workflow](https://github.com/telente-technologies/nantty/actions/runs/49328788041) also passed on that exact head: frozen dependency installation, clean Expo iOS prebuild, CocoaPods installation, and unsigned simulator compilation. No Apple signing credentials were used.

On that implementation commit, mobile TypeScript passed; lint completed with 0 errors and 252 warnings; the focused `androidWebRtcCompatibility.test.ts` and `liveCameraEffects.service.test.ts` suites passed (5 tests total). A full Jest run is not claimed as green: an earlier run reported passing assertions but hit a Jest-environment teardown error in the unrelated `profileRule.test.ts` and did not exit.

These are build-time and focused source-compatibility checks, not livestream runtime validation. Stage entry, exit and end flows, changing or removing camera backgrounds, effect/track cleanup, and mobile-to-desktop interoperability still need verification in simulator or real-device/browser sessions. No physical-device, desktop-browser, or live broadcast testing has been performed; do not infer those behaviors or production readiness from successful compilation.

The Android APK workflow also runs on pull requests changing mobile native manifests, config, plugins, the Kaleidoscope patch, the pnpm lockfile or workspace configuration, or the workflow itself. The shared lockfile and workspace paths can also match changes outside mobile. The existing `ENABLE_APK_BUILD` repository variable must be `true`; normal GitHub Actions approval policies still apply.

The `iOS Simulator` GitHub Actions workflow runs a clean Expo iOS prebuild, CocoaPods install, and unsigned simulator build on pull requests affecting the mobile native dependencies, or by manual dispatch. It uses no Apple signing credentials. The successful simulator compilation does not claim simulator runtime or device testing.

At documentation-only commit `e117348a1b7965cab5dc6722d74ed00990aa100a`, the [Android](https://github.com/telente-technologies/nantty/actions/runs/49543496236) and [iOS](https://github.com/telente-technologies/nantty/actions/runs/49543496242) PR checks were awaiting maintainer approval (`action_required`); the successful native builds above do not bypass those checks.

## Keyboard handling

Every text input must sit inside a keyboard-safe container. `src/components/ui/__tests__/keyboardSafeInputs.test.ts` fails the build when one doesn't.

| Situation | Use |
| --- | --- |
| Form or long screen (settings, auth, checkout, seller forms) | `KeyboardAwareForm` under the `Header`, or `KeyboardScrollScreen` for screen + header + form. Pass the primary button as `footer` to keep it above the keyboard. |
| Settings page | `SettingsPage` (already a `KeyboardAwareForm`) |
| Auth step | `AuthStep` (already a `KeyboardAwareForm`) |
| Bottom composer or action bar (chat, comments, reply, create-group button) | `KeyboardStickyFooter`, or `KeyboardSpacer` directly below a composer that draws its own bar |
| Search field on top of a list | `<KeyboardSpacer restingHeight={0} />` after the list, so the list ends above the keyboard (pass `offset` = tab bar height inside tabs) |
| Sheet with inputs | `BottomSheet` with `scrollable` (and `footerActions` for the primary button). For a search + list sheet, give the list `flexShrink: 1`. |
| Full-screen modal with inputs | `FullScreenModal` (scrollable by default) |

Rules:

- Import keyboard APIs only from `@/components/ui/keyboardController`, never from `react-native-keyboard-controller` directly. The adapter uses the native library when its module is present and falls back to React Native's `Keyboard` APIs otherwise, so nothing crashes where the module is missing.
- Keep headers outside the scrolling or lifting area. Only content below the header moves.
- Tapping empty space dismisses the keyboard (`Screen`, `FrameAwareModal`). Composers focus only on an explicit Reply (`focusRequest`).
- Android uses `softwareKeyboardLayoutMode: "resize"` in `app.json`, which `react-native-keyboard-controller` needs.
