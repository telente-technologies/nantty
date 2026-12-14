# Nantty mobile

## Android live camera backgrounds

Kaleidoscope 2.8.8 documents support for LiveKit, but its Android processor imports use `com.oney.WebRTCModule.videoEffects`. The installed `@livekit/react-native-webrtc` 150.2.0 exposes those types under `io.livekit.reactnative.webrtc.videoEffects`. The pnpm patch changes only these imports; Kaleidoscope still links the autolinked LiveKit Gradle project and uses its MediaPipe segmentation and processor registry. Re-evaluate the patch when either package changes. Do not install the standard `react-native-webrtc` alongside the LiveKit fork.

On the [hosted agent run](https://github.com/telente-technologies/nantty/actions/runs/49290917135), `pnpm install --frozen-lockfile --filter @nantty/mobile...`, mobile TypeScript, mobile lint, the camera Jest tests, and `npx expo prebuild --platform android --no-install --clean` passed. Lint reported existing warnings. Expo Android autolinking listed only `@livekit/react-native-webrtc`; LiveKit's JavaScript track and Android module both use `LKRNWebRTCModule`.

The full `pnpm --filter @nantty/mobile test --runInBand` run reported 239 suites and 1,165 tests passed, but emitted an asynchronous `profileRule.test.ts` teardown error and did not exit; it was stopped after reporting its results.

The subsequent `./gradlew assembleRelease --no-daemon` and a targeted `:react-native-webrtc-kaleidoscope:compileReleaseKotlin` attempt stopped during Gradle settings evaluation: the Foojay resolver plugin could not be resolved. The runner could not resolve `dl.google.com`. Neither the previously failing task nor an APK was verified in this run. The [original APK workflow failure](https://github.com/telente-technologies/nantty/actions/runs/49285337654/job/151638418730) is the baseline; rerun the clean prebuild and release APK build on a runner with access to the configured Gradle repositories.

No device or iOS runtime testing was performed. The installed LiveKit fork also prefixes iOS processor symbols with `LKRN`, while Kaleidoscope 2.8.8 references the unprefixed names; iOS build compatibility needs separate validation.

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
