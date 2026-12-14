# Nantty mobile

## Live camera backgrounds

Kaleidoscope 2.8.8 documents support for LiveKit, but its Android processor imports use `com.oney.WebRTCModule.videoEffects` and its iOS code uses the unprefixed processor symbols. The installed `@livekit/react-native-webrtc` 150.2.0 exposes the Android types under `io.livekit.reactnative.webrtc.videoEffects` and the iOS types as `LKRNProcessorProvider` and `LKRNVideoFrameProcessorDelegate`. The pnpm patch maps both platforms to the types supplied by the single autolinked LiveKit implementation. Its MediaPipe segmentation and processor registry remain enabled. Kaleidoscope's Expo module name `RnWebrtcKaleidoscope` matches its JavaScript binding, and the LiveKit track API calls the matching native `mediaStreamTrackSetVideoEffects` method. Re-evaluate the patch when either package changes. Do not install the standard `react-native-webrtc` alongside the LiveKit fork.

On the [hosted agent run](https://github.com/telente-technologies/nantty/actions/runs/49290917135), `pnpm install --frozen-lockfile --filter @nantty/mobile...`, mobile TypeScript, mobile lint, the camera Jest tests, and `npx expo prebuild --platform android --no-install --clean` passed. Lint reported existing warnings. Expo Android autolinking listed only `@livekit/react-native-webrtc`; LiveKit's JavaScript track and Android module both use `LKRNWebRTCModule`.

The full `pnpm --filter @nantty/mobile test --runInBand` run reported 239 suites and 1,165 tests passed, but emitted `ReferenceError: You are trying to require a file after the Jest environment has been torn down` from `src/components/profile/__tests__/profileRule.test.ts` through `src/mocks/index.ts:176` (`URLSearchParams`) and did not exit. Running `profileRule.test.ts` alone passed all 12 tests but emitted overlapping `act()` warnings and also did not exit. This test and its mocks are unrelated to the camera compatibility test; the full run is not considered clean.

The subsequent `./gradlew assembleRelease --no-daemon` and a targeted `:react-native-webrtc-kaleidoscope:compileReleaseKotlin` attempt stopped during Gradle settings evaluation: the Foojay resolver plugin could not be resolved. The runner could not resolve `dl.google.com`. Neither the previously failing task nor an APK was verified in this run. The [original APK workflow failure](https://github.com/telente-technologies/nantty/actions/runs/49285337654/job/151638418730) is the baseline; rerun the clean prebuild and release APK build on a runner with access to the configured Gradle repositories.

The separately dispatched [Android APK workflow](https://github.com/telente-technologies/nantty/actions/runs/49297535111) succeeded at commit `0bd60daa`: `:react-native-webrtc-kaleidoscope:compileReleaseKotlin` and `assembleRelease` completed, and the [APK artifact](https://github.com/telente-technologies/nantty/actions/runs/49297535111/artifacts/16760082988) was uploaded. This predates the iOS patch and does not validate iOS.

The Android APK workflow also runs on pull requests changing mobile native manifests, config, plugins, the Kaleidoscope patch, the pnpm lockfile or workspace configuration, or the workflow itself. The shared lockfile and workspace paths can also match changes outside mobile. The existing `ENABLE_APK_BUILD` repository variable must be `true`; normal GitHub Actions approval policies still apply.

The `iOS Simulator` GitHub Actions workflow runs a clean Expo iOS prebuild, CocoaPods install, and unsigned simulator build on pull requests affecting the mobile native dependencies, or by manual dispatch. It uses no Apple signing credentials. This Linux run cannot execute that hosted macOS build; no iOS native compilation, simulator runtime, or device testing is claimed.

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
