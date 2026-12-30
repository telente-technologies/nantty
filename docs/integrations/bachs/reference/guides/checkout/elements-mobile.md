---
agent:
  instructions: Use this search API to find relevant content across this site with keywords or natural-language queries, instead of crawling individual pages. Results are returned in Markdown.
  endpoint: https://docs.bachs.io/.well-known/search?q={query}
  method: GET
  documentation: https://developers.cloudflare.com/ai-search/how-to/search-for-agents/
---

> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Accept payments in mobile apps with Bachs Elements

> Embed native Payment Sheets, inline Elements, and PCI-isolated card inputs across iOS, Android, Flutter, and React Native.

> [!NOTE]
>
> Bachs Elements for Mobile supports one-time payments across **iOS (SwiftUI & UIKit)**, **Android (Kotlin & Jetpack Compose)**, **Flutter**, and **React Native**. While testing in sandbox, create sessions with your sandbox secret key (`sk_sandbox_...`) on `https://sandbox-api.bachs.io` and point the mobile SDK to the sandbox environment.

Bachs Elements for Mobile gives your mobile app a native checkout sheet and embeddable payment fields without exposing raw card numbers, CVCs, PINs, or OTPs to your app code. Sensitive inputs run inside an isolated Bachs WebView runtime (`/elements/mobile`) backed by native chrome — modal sheet transitions, loading skeletons, Pay button, keyboard handling, and a dedicated in-app redirect sheet for 3D Secure and OPay.

## Choose your integration surface

Every mobile SDK provides the same three surfaces:

| Surface | What Bachs renders | Best for |
| - | - | - |
| **1. Payment Sheet** | Native bottom sheet with merchant header, formatted total, Pay button, and all enabled payment methods (cards, bank transfer, OPay, mobile money, crypto) | Fastest drop-in mobile checkout |
| **2. Inline Payment Element** | Embeds the multi-method payment form directly inside your own screen and scroll view, driven by your own Pay button | Custom checkout screens where you own the header, summary, and submit button |
| **3. Card Box** | Compact card-only input supporting `NGN` vault cards and international (`USD`) cards plus inline PIN/OTP/AVS challenges | Apps that build their own payment method picker and only need PCI-isolated card capture |

## How it works

**1. Create an embedded Checkout Session on your server**

Call `POST /v1/checkout-sessions` with `"ui_mode": "embedded"` and return only `checkout_id` and `client_secret` to your mobile app. Keep your secret key on your backend.

**2. Prewarm and prefetch ahead of checkout**

Warm the SDK's pooled WebView when the buyer opens their cart or checkout review screen, and prefetch the checkout bootstrap payload as soon as `client_secret` arrives so the sheet opens with minimal wait.

**3. Present the Payment Sheet or mount an Element**

Present the drop-in Payment Sheet for a full modal flow, or mount `BachsPaymentElement` / `BachsCardElement` with a `BachsCheckoutController` and call `confirm()` from your own Pay button.

**4. Handle redirects and fulfil on the webhook**

Bank 3D Secure pages and OPay redirects open automatically inside the SDK's full-width in-app redirect sheet (and hand custom wallet schemes such as `opay://` or `intent://` to the OS). Fulfil orders on your server from signed `checkout.completed` and `collection.succeeded` webhooks.

## Install the SDK

> [tab] iOS (SwiftPM)
>
> Add `bachs-ios` in Xcode (**File → Add Package Dependencies…**) or in `Package.swift`:
>
> ```swift Package.swift theme={"dark"}
> dependencies: [
>     .package(url: "https://github.com/bachsdev/bachs-ios", from: "0.1.0"),
> ]
> ```
>
> Requires **iOS 16.0+** and **Swift 5.9+** with zero third-party dependencies.

> [tab] Android (Gradle)
>
> Add the SDK dependency in your app's `build.gradle.kts` (requires **Android API 24+** and Jetpack Compose):
>
> ```kotlin build.gradle.kts theme={"dark"}
> dependencies {
>     implementation("io.bachs:bachs-android:0.1.0")
> }
> ```
>
> If installing directly from GitHub via JitPack, add `maven("https://jitpack.io")` to `settings.gradle.kts` and use `implementation("com.github.bachsdev:bachs-android:0.1.0")`.

> [tab] Flutter
>
> ```bash theme={"dark"}
> flutter pub add bachs_flutter
> ```
>
> Supports **iOS 15.0+** and **Android API 21+** (`Dart >=3.6.0`, `Flutter >=3.27.0`).

> [tab] React Native & Expo
>
> Works out of the box in **Expo Go**, **Expo Dev Builds**, and **Bare React Native** (including New Architecture / Fabric):
>
> ```bash Expo theme={"dark"}
> npm install @bachs/react-native
> npx expo install react-native-webview
> ```
>
> ```bash Bare React Native theme={"dark"}
> npm install @bachs/react-native react-native-webview
> cd ios && pod install
> ```

## Step 1: Create an embedded session on your server

Use the exact same server endpoint as web Elements:

```bash cURL theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: mobile-order-123-create" \
  -d '{
    "ui_mode": "embedded",
    "pricing": {
      "currency": "NGN",
      "amount": "25000.00"
    },
    "success_url": "https://shop.example.com/orders/mobile-order-123/return",
    "customer": {
      "email": "ada@example.com",
      "name": "Ada Okafor"
    },
    "reference": "mobile-order-123"
  }'
```

Return `client_secret` (and `checkout_id` for order reconciliation) from your backend to your mobile client.

> [!WARNING]
>
> Never embed your Bachs secret key (`sk_sandbox_...` or `sk_live_...`) inside a mobile binary. Only the short-lived `client_secret` should ever reach the device.

## Step 2: Present the Payment Sheet

> [tab] iOS (SwiftUI)
>
> ```swift theme={"dark"}
> import SwiftUI
> import BachsSDK
>
> struct CartView: View {
>     @State private var clientSecret: String?
>     @State private var showSheet = false
>
>     var body: some View {
>         Button("Pay NGN 25,000.00") {
>             Task {
>                 let secret = try await MyAPI.createCheckoutSession()
>                 clientSecret = secret
>                 showSheet = true
>             }
>         }
>         .onAppear {
>             // Pre-boot a warm WKWebView while the buyer reviews their cart.
>             Bachs.warmUp(environment: .sandbox)
>         }
>         .bachsPaymentSheet(
>             isPresented: $showSheet,
>             clientSecret: clientSecret,
>             environment: .sandbox,
>             appearance: .default,
>             layout: .tabs, // .accordion (default) or .tabs
>             merchantName: "Lagoon Line",
>             currency: "NGN",
>             email: "ada@example.com",
>             returnUrlPrefix: "https://shop.example.com/orders/"
>         ) { result in
>             if result.completed {
>                 print("Paid charge:", result.chargeId ?? "")
>             }
>         }
>     }
> }
> ```
>
> From UIKit, call `Bachs.presentPaymentSheet(from: viewController, clientSecret: secret, environment: .sandbox, layout: .tabs) { result in ... }`.

> [tab] Android (Compose)
>
> ```kotlin theme={"dark"}
> import androidx.compose.runtime.*
> import androidx.compose.ui.platform.LocalContext
> import io.bachs.sdk.*
>
> @Composable
> fun CartScreen() {
>     val context = LocalContext.current
>     var clientSecret by remember { mutableStateOf<String?>(null) }
>     var showSheet by remember { mutableStateOf(false) }
>
>     LaunchedEffect(Unit) {
>         Bachs.warmUp(context, BachsEnvironment.Sandbox)
>     }
>
>     // Trigger checkout from your button and set clientSecret + showSheet = true
>     BachsPaymentSheet(
>         visible = showSheet,
>         clientSecret = clientSecret,
>         environment = BachsEnvironment.Sandbox,
>         appearance = BachsAppearance.Default,
>         layout = BachsLayout.Tabs, // Accordion (default) or Tabs
>         merchantName = "Lagoon Line",
>         currency = "NGN",
>         email = "ada@example.com",
>         returnUrlPrefix = "https://shop.example.com/orders/",
>         onDismiss = { result ->
>             showSheet = false
>             if (result.completed) {
>                 println("Paid charge: ${result.chargeId}")
>             }
>         },
>     )
> }
> ```
>
> From classic Views / Activities, call `Bachs.presentPaymentSheet(activity = this, clientSecret = secret, environment = BachsEnvironment.Sandbox) { result -> ... }`.

> [tab] Flutter
>
> ```dart theme={"dark"}
> import 'package:flutter/material.dart';
> import 'package:bachs_flutter/bachs_flutter.dart';
>
> class CartScreen extends StatefulWidget {
>   const CartScreen({super.key});
>
>   @override
>   State<CartScreen> createState() => _CartScreenState();
> }
>
> class _CartScreenState extends State<CartScreen> {
>   @override
>   void initState() {
>     super.initState();
>     Bachs.warmUp(environment: BachsEnvironment.sandbox);
>   }
>
>   Future<void> _openCheckout() async {
>     final clientSecret = await myApi.createCheckoutSession();
>     if (!mounted) return;
>
>     final result = await Bachs.presentPaymentSheet(
>       context,
>       clientSecret: clientSecret,
>       environment: BachsEnvironment.sandbox,
>       appearance: const BachsAppearance(),
>       layout: BachsLayout.tabs, // accordion (default) or tabs
>       merchantName: 'Lagoon Line',
>       currency: 'NGN',
>       email: 'ada@example.com',
>       returnUrlPrefix: 'https://shop.example.com/orders/',
>     );
>
>     if (result.completed) {
>       debugPrint('Paid charge: ${result.chargeId}');
>     }
>   }
>
>   @override
>   Widget build(BuildContext context) {
>     return ElevatedButton(
>       onPressed: _openCheckout,
>       child: const Text('Pay NGN 25,000.00'),
>     );
>   }
> }
> ```

> [tab] React Native
>
> ```tsx theme={"dark"}
> import { useState } from 'react';
> import { Button, View } from 'react-native';
> import {
>   BachsEnvironment,
>   BachsPaymentSheet,
>   BachsWebViewPrewarmer,
> } from '@bachs/react-native';
>
> export function CartScreen() {
>   const [clientSecret, setClientSecret] = useState<string | null>(null);
>   const [visible, setVisible] = useState(false);
>
>   async function openCheckout() {
>     const secret = await myApi.createCheckoutSession();
>     setClientSecret(secret);
>     setVisible(true);
>   }
>
>   return (
>     <View>
>       {/* Optional 0x0 prewarmer keeps the mobile runtime hot in memory */}
>       <BachsWebViewPrewarmer environment={BachsEnvironment.sandbox} />
>
>       <Button title="Pay NGN 25,000.00" onPress={openCheckout} />
>
>       <BachsPaymentSheet
>         visible={visible}
>         clientSecret={clientSecret}
>         environment={BachsEnvironment.sandbox}
>         layout="tabs" // "accordion" (default) or "tabs"
>         merchantName="Lagoon Line"
>         currency="NGN"
>         email="ada@example.com"
>         returnUrlPrefix="https://shop.example.com/orders/"
>         onDismiss={(result) => {
>           setVisible(false);
>           if (result.completed) {
>             console.log('Paid charge:', result.chargeId);
>           }
>         }}
>       />
>     </View>
>   );
> }
> ```

## Inline Payment Element and Card Box

When you want to render your own checkout screen and Pay button, mount `BachsPaymentElement` (all methods) or `BachsCardElement` (card-only) and drive submission through a `BachsCheckoutController`.

> [tab] iOS (SwiftUI)
>
> ```swift theme={"dark"}
> struct CustomCheckoutView: View {
>     let clientSecret: String
>     @StateObject private var controller = BachsCheckoutController()
>
>     var body: some View {
>         VStack(spacing: 16) {
>             BachsCardElement(
>                 clientSecret: clientSecret,
>                 controller: controller,
>                 environment: .sandbox,
>                 currency: "NGN",
>                 email: "ada@example.com"
>             ) { chargeId in
>                 print("Succeeded:", chargeId)
>             }
>
>             Button("Pay now") {
>                 Task {
>                     let result = await controller.confirm()
>                     if let error = result.error {
>                         print(error.message)
>                     }
>                 }
>             }
>             .disabled(!controller.state.ready || controller.state.busy)
>         }
>     }
> }
> ```

> [tab] Android (Compose)
>
> ```kotlin theme={"dark"}
> @Composable
> fun CustomCheckoutScreen(clientSecret: String) {
>     val controller = remember { BachsCheckoutController() }
>     val state by controller.state.collectAsState()
>     val scope = rememberCoroutineScope()
>
>     Column {
>         BachsCardElement(
>             clientSecret = clientSecret,
>             controller = controller,
>             environment = BachsEnvironment.Sandbox,
>             currency = "NGN",
>             email = "ada@example.com",
>             onSucceeded = { chargeId -> println("Succeeded: $chargeId") },
>         )
>
>         Button(
>             enabled = state.ready && !state.busy,
>             onClick = {
>                 scope.launch {
>                     val result = controller.confirm()
>                     result.error?.let { println(it.message) }
>                 }
>             },
>         ) {
>             Text("Pay now")
>         }
>     }
> }
> ```

> [tab] Flutter
>
> ```dart theme={"dark"}
> final controller = BachsCheckoutController();
>
> Column(
>   children: [
>     BachsCardElement(
>       clientSecret: clientSecret,
>       controller: controller,
>       environment: BachsEnvironment.sandbox,
>       currency: 'NGN',
>       email: 'ada@example.com',
>       onSucceeded: (chargeId) => debugPrint('Succeeded: $chargeId'),
>     ),
>     ValueListenableBuilder<BachsCheckoutState>(
>       valueListenable: controller.state,
>       builder: (context, state, _) => ElevatedButton(
>         onPressed: state.ready && !state.busy
>             ? () async {
>                 final result = await controller.confirm();
>                 if (result.error != null) {
>                   debugPrint(result.error!.message);
>                 }
>               }
>             : null,
>         child: const Text('Pay now'),
>       ),
>     ),
>   ],
> );
> ```

> [tab] React Native
>
> ```tsx theme={"dark"}
> import { Button, View } from 'react-native';
> import {
>   BachsCardElement,
>   BachsEnvironment,
>   useBachsCheckoutController,
>   useBachsCheckoutState,
> } from '@bachs/react-native';
>
> export function CustomCheckoutScreen({ clientSecret }: { clientSecret: string }) {
>   const controller = useBachsCheckoutController();
>   const state = useBachsCheckoutState(controller);
>
>   return (
>     <View>
>       <BachsCardElement
>         clientSecret={clientSecret}
>         controller={controller}
>         environment={BachsEnvironment.sandbox}
>         currency="NGN"
>         email="ada@example.com"
>         onSucceeded={(chargeId) => console.log('Succeeded:', chargeId)}
>       />
>       <Button
>         title="Pay now"
>         disabled={!state.ready || state.busy}
>         onPress={async () => {
>           const result = await controller.confirm();
>           if (result.error) console.log(result.error.message);
>         }}
>       />
>     </View>
>   );
> }
> ```

## Performance best practices

Every mobile SDK ships with built-in pooling and native bootstrap prefetching so opening checkout feels immediate:

1. **Warm the WebView pool on your cart or review screen** (`Bachs.warmUp(...)` on iOS/Android/Flutter, `<BachsWebViewPrewarmer />` on React Native). This moves WebView process boot and JS parsing off the tap-to-pay path.
2. **Prefetch checkout bootstrap data as soon as you receive `client_secret`:**
   * **iOS:** `Bachs.prefetch(clientSecret: secret, environment: .sandbox, layout: .tabs, currency: "NGN")` — or call `Bachs.prepare(clientSecret: ...)` to pre-render inside the parked WebView for zero-skeleton open.
   * **Android:** `Bachs.prefetch(context, clientSecret = secret, environment = BachsEnvironment.Sandbox, layout = BachsLayout.Tabs, currency = "NGN")`
   * **Flutter:** `BachsWebViewPool.prefetch(clientSecret: secret, environment: BachsEnvironment.sandbox, layout: BachsLayout.tabs, currency: 'NGN')`
   * **React Native:** `prefetchBachsCheckout({ clientSecret: secret, environment: BachsEnvironment.sandbox, layout: 'tabs', currency: 'NGN' })`
3. **Pass `currency` when known.** When `currency` is supplied, the bootstrap endpoint skips IP geolocation and fetches the initial quote in the same single round-trip.

## Appearance, layouts, and backdrop behavior

Mobile Elements uses the exact same `appearance` schema as [Style Bachs Elements (Appearance API)](https://docs.bachs.io/guides/checkout/elements-appearance.md):

* **Themes:** `bachs` (default), `stripe`, `night`, and `flat`.
* **Layouts:** `accordion` (default — starts collapsed to match hosted checkout) or `tabs` (horizontal Card-first method strip).
* **Variables & rules:** Pass `variables` (`colorPrimary`, `colorBackground`, `colorText`, `colorTextSecondary`, `borderRadius`, etc.), `rules`, and `fonts`. The native Payment Sheet header, loading skeleton, Pay button, confirmation dialog, and Redirect Sheet automatically inherit your `colorBackground`, `colorPrimary`, and `colorText` tokens.
* **Redirect Sheet customization:** Override `title`, `backgroundColor`, `headerColor`, `accentColor`, `cornerRadius` / `borderRadius`, and `heightFraction` via `BachsRedirectSheetStyle`.
* **Smart backdrop dismissal:** Tapping outside the Payment Sheet closes immediately when idle, dismisses only the keyboard if open, and shows a subtle frosted **Close checkout** pill when the buyer has partially entered card or phone details (preventing accidental data loss). Leaving during an active payment or bank transfer prompts with a Bachs-themed confirmation overlay.

## Redirects, 3D Secure, and deep links

* **3D Secure & OPay:** When a card bank requires 3D Secure or the buyer chooses OPay, the SDK opens a full-width in-app `BachsRedirectSheet` with a padlock header and progress bar. Closing the redirect sheet drops the buyer right back on the Payment Sheet so they can retry or switch methods.
* **Return detection:** Pass `returnUrlPrefix` matching your Checkout Session's `success_url` prefix. As soon as Bachs records the return or navigates to `returnUrlPrefix`, the redirect sheet closes and the Payment Sheet refreshes status immediately.
* **Wallet app handoff:** Custom schemes (such as `opay://` or Android `intent://` links) are handed to the OS, with automatic `browser_fallback_url` support if the app is not installed. When the buyer returns to your app, the SDK refreshes the charge status automatically.

## Go live

Switch the SDK environment and your server credentials together:

| Setting | Sandbox | Live |
| - | - | - |
| API base URL (server) | `https://sandbox-api.bachs.io` | `https://api.bachs.io` |
| Secret key (server) | `sk_sandbox_...` | `sk_live_...` |
| Mobile SDK environment | `Sandbox` (`https://sandbox-checkout.bachs.io`) | `Live` (`https://checkout.bachs.io`) |

## Next steps

* [Build a custom checkout with Bachs Elements (Web)](https://docs.bachs.io/guides/checkout/elements.md): web Payment Element, Card box, and split card fields.
* [Style Bachs Elements (Appearance API)](https://docs.bachs.io/guides/checkout/elements-appearance.md): full list of themes, variables, rules, and custom fonts.
* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md): verify `X-Bachs-Signature-V2` and fulfil orders on `checkout.completed` and `collection.succeeded`.
* [Sandbox](https://docs.bachs.io/integrate/sandbox.md): test cards, mobile money numbers, and simulated payouts.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.