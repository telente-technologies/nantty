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

# Build a custom checkout with Bachs Elements

> Embed secure payment fields inside your own checkout page with Bachs Composable Elements.

> [!NOTE]
>
> Bachs Elements supports one-time payments. While you integrate in sandbox or staging, use your sandbox secret key (`sk_sandbox_...`), the sandbox API (`https://sandbox-api.bachs.io`), and the sandbox script (`https://sandbox-checkout.bachs.io/v1/bachs.js`).

Bachs Elements lets you build a checkout directly on your own page without ever touching raw card numbers, CVCs, PINs, or OTPs. Sensitive payment inputs live inside isolated Bachs iframes, so your JavaScript never sees card details, which keeps your app out of heavy PCI compliance while you keep full control over your checkout design, customer fields, currency switcher, and Pay button.

## Choose your level of control

Bachs Elements comes in three levels, depending on how much of the checkout UI you want Bachs to render versus build yourself:

| Level | Boxes you mount | Supported methods and currencies | Best for |
| - | - | - | - |
| **1. Payment Element** | `payment` | All enabled methods and currencies in one prebuilt widget (cards, bank transfer, mobile money, crypto) | Fastest embedded setup with minimal frontend code |
| **2. Card box** | `card`, `verification` | Card payments in any enabled currency, including `NGN` and `USD` | Your own checkout layout and method picker with multi-currency card support |
| **3. Split card fields** | `cardNumber`, `cardExpiry`, `cardCvc`, `verification` | `NGN` card payments (all three card boxes must be mounted) | Full control over where each card input sits in your grid or form |

> [!NOTE]
>
> Inside a single checkout session, `payment`, `card`, and split card fields (`cardNumber`, `cardExpiry`, `cardCvc`) are mutually exclusive. Mount one `verification` box alongside `card` or split card fields so inline bank challenges (PIN, OTP, billing address, or 3DS) have a place to render.

### What about bank transfer, mobile money, and crypto?

* **Using the drop-in Payment Element?** Bachs renders bank transfer, mobile money, and crypto flows inside the widget automatically.
* **Using Card box or Split card fields?** There is no iframe to mount for bank transfers or crypto: you render those screens yourself. Call `checkout.confirm()` and Bachs returns the structured account details, deposit address, QR payload, and status directly to your app so you can display them in your own UI. For mobile money, you render the network selector and phone input yourself and keep a `verification` box mounted in case the wallet asks for an OTP. See [Add other payment methods](#add-other-payment-methods) for examples.

## What your page owns vs. what Bachs isolates

Here is how a composable checkout splits on your page: your app renders the email field, totals, and Pay button, while Bachs isolates only the card inputs and verification prompt in secure iframes. Select any part below to see who owns it.

*Image: A checkout page split into what you build and what Bachs hosts. Your page owns the email field and the Pay button. Bachs hosts the cardNumber, cardExpiry, cardCvc and verification boxes in iframes. The verification box takes no space until the bank asks for a PIN, a code or an address.*

## Try it out

Switch between **Payment Element**, **Card box**, and **Split card fields**, customize **Setup**, **Variables**, and **Rules**, and toggle **Outline the Bachs boxes** to see the iframe boundaries. Open **Vanilla JS** or **React** to copy the exact setup you built.

*Image: An interactive Bachs Elements playground. Pick what to mount (Payment Element, Card box, or Split card fields), customize Setup, Variables, and Rules with live preview highlighting, and copy the generated Vanilla JS or React code.*

## Real-world examples

Explore a Lagos ferry booking (**Lagoon Line**), an editorial dining checkout (**Ember Supper Club**), a merchant-rendered **Crypto checkout**, and an embedded **USD Card** form with six Appearance presets. Toggle **Outline Bachs iframes** to see what Bachs hosts, or open **Code** to copy the setup.

*Four Bachs Elements checkout examples show Lagoon Line with custom split card fields, Ember Supper Club with editorial styling, Crypto checkout with merchant-rendered deposit instructions, and USD Card with six Appearance presets. Each USD preset styles the embedded form surface, email, card and billing fields, selected control, and Pay button. The Code view shows the selected preset's configuration.*

## How it works

**1. Create an embedded session on your server**

Your backend calls `POST /v1/checkout-sessions` with `ui_mode: "embedded"` and gets back a `checkout_id` and a `client_secret`. The amount and currency are locked on your server.

**2. Initialize checkout in the browser**

Your frontend loads `/v1/bachs.js` and calls `window.Bachs().initCheckout({ clientSecret })` (or `bachs.elements({ clientSecret })` for the drop-in Payment Element). Subscribe to `change` events to keep your UI in sync with live quotes, available payment methods, and verification steps.

**3. Mount only the secure inputs you need**

Mount either the drop-in `payment` widget, the single `card` box, or split card fields (`cardNumber`, `cardExpiry`, `cardCvc`) plus a `verification` box. For bank transfers and crypto outside the Payment Element, render the returned payment instructions directly in your own UI.

**4. Confirm and fulfil on the webhook**

Your Pay button calls `checkout.confirm()` (or `bachs.confirmPayment({ elements })`). When the customer completes any required bank verification (PIN, OTP, billing address, or 3DS), Bachs sends signed `checkout.completed` and `collection.succeeded` webhooks to your server. Fulfil the order from those webhooks.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`) with `payments:write` and `payments:read` scopes. Keep it on your server. See [API keys and authentication](https://docs.bachs.io/authentication.md).
* A **webhook endpoint** to receive verified payment events. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).
* **HTTPS in production.** Local development works on `http://localhost` and `http://127.0.0.1`, but deployed merchant pages must run over HTTPS.

> [!WARNING]
>
> Do not load `/v1/bachs.js` on the same page as the older overlay script (`/bachs.js`). Both scripts define `window.Bachs`, and loading both will overwrite one with the other.

## Quickstart: build a composable checkout

The steps below walk through a complete integration using split card fields for an NGN payment. After the quickstart, see [Add other payment methods](#add-other-payment-methods) for multi-currency cards, bank transfers, mobile money, and crypto.

**1. Create an embedded checkout session on your server**

Call `POST /v1/checkout-sessions` from your backend with `"ui_mode": "embedded"` and a `success_url` (or its alias `return_url`). Return only `checkout_id` and `client_secret` to your browser.

You can price the session with inline `pricing` (shown below) or a `product_cart` of existing products. Omit `payment_method_types` to offer every payment method enabled on your account.

> [!WARNING]
>
> Create checkout sessions on your server only. Never send your secret API key (`sk_sandbox_...` or `sk_live_...`) to the browser. Save `checkout_id` alongside your order so you can reconcile webhooks and page reloads.

```bash cURL theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-123-create" \
  -d '{
    "ui_mode": "embedded",
    "pricing": {
      "currency": "NGN",
      "amount": "12500.00"
    },
    "payment_method_types": ["NGN_CARD", "NGN_BANK_TRANSFER"],
    "success_url": "https://shop.example.com/orders/order-123/return",
    "customer": {
      "email": "ngozi@example.com",
      "name": "Ngozi Okafor"
    },
    "reference": "order-123"
  }'
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_2N3o4P5q6R7s8T9u",
  "status": "open",
  "mode": "payment",
  "source_type": "API",
  "amount": "12500.00",
  "currency": "NGN",
  "reference": "order-123",
  "checkout_url": null,
  "client_secret": "V8xQ2mZpLj9RfTa",
  "expires_at": "2026-11-24T13:00:00Z",
  "created_at": "2026-11-24T12:00:00Z"
}
```

In embedded mode, `checkout_url` is always `null`. The `client_secret` authorizes the browser to pay this single session until `expires_at` (60 minutes by default, configurable from 1 to 1,440 minutes with `expires_in_minutes`).

**2. Load bachs.js and initialize checkout**

Add the Elements script to your checkout page as a standard `<script>` tag. Do not add `type="module"`, because the SDK reads `document.currentScript.src` to locate its secure iframe origin.

```html theme={"dark"}
<script src="https://sandbox-checkout.bachs.io/v1/bachs.js"></script>
```

Then call `window.Bachs().initCheckout({ clientSecret })` with the `client_secret` returned by your server. You do not need a publishable key.

```js theme={"dark"}
const bachs = window.Bachs();

const checkout = await bachs.initCheckout({
  clientSecret,
  appearance: {
    theme: "bachs",
    variables: {
      colorPrimary: "#5266eb",
      borderRadius: "8px",
    },
  },
});

// Subscribe to state updates and render the initial snapshot right away.
checkout.on("change", renderCheckout);
renderCheckout(checkout);
```

Every `change` callback receives the full checkout snapshot (the same properties you can read directly on `checkout`):

* **Totals and timing:** `amount`, `amountCurrency`, `currency`, `currencies`, `expiresAt`, `quoteExpiresAt`. Note that `amount` can be `null` briefly while a fresh quote loads.
* **Customer:** `email`, `name`.
* **Payment selection:** `paymentMethods` (available families: `"card"`, `"bank_transfer"`, `"mobile_money"`, `"crypto"`), `paymentMethod` (active family), `method` (underlying corridor code such as `"NGN_CARD"`).
* **Progress:** `status`, `chargeId`, `verification`, `instructions`, `cryptoDeposit`.

**3. Mount the card and verification boxes**

Create empty containers in your HTML for the card inputs and verification area, alongside your own inputs and Pay button.

```html theme={"dark"}
<form id="checkout-form">
  <label for="buyer-email">Email</label>
  <input id="buyer-email" type="email" required />

  <label>Card number</label>
  <div id="card-number"></div>
  <span id="card-brand"></span>

  <div class="card-row">
    <div>
      <label>Expiry</label>
      <div id="card-expiry"></div>
    </div>
    <div>
      <label>CVC</label>
      <div id="card-cvc"></div>
    </div>
  </div>

  <!-- Stays empty until bank verification (PIN, OTP, address, or 3DS) is needed -->
  <div id="verification"></div>

  <p id="payment-error" role="alert"></p>

  <button id="pay-button" type="submit">Pay now</button>
  <button id="resend-button" type="button" hidden>Resend code</button>
</form>
```

Select the currency and payment method, then create and mount each box. Split card fields emit a `change` event with `{ elementType, complete, empty, brand }` whenever input validity or the card brand changes.

```js theme={"dark"}
await checkout.updateCurrency("NGN");
await checkout.updatePaymentMethod("card");

const fieldState = { cardNumber: false, cardExpiry: false, cardCvc: false };

const cardNumber = checkout.create("cardNumber");
const cardExpiry = checkout.create("cardExpiry");
const cardCvc = checkout.create("cardCvc");
// Pass actions: "never" so Bachs hides its built-in Resend and Cancel links
// and your own #resend-button handles resending codes instead.
const verification = checkout.create("verification", { actions: "never" });

cardNumber.on("change", ({ complete, brand }) => {
  fieldState.cardNumber = complete;
  document.querySelector("#card-brand").textContent = brand ?? "";
});
cardExpiry.on("change", ({ complete }) => {
  fieldState.cardExpiry = complete;
});
cardCvc.on("change", ({ complete }) => {
  fieldState.cardCvc = complete;
});

await cardNumber.mount("#card-number");
await cardExpiry.mount("#card-expiry");
await cardCvc.mount("#card-cvc");
await verification.mount("#verification");
```

> [!TIP]
>
> The `verification` box takes zero space until a payment requires extra verification. Always mount it before calling `checkout.confirm()` when using split card fields, the `card` box, or custom mobile money inputs. If you omit `{ actions: "never" }`, Bachs renders **Resend code** and **Cancel** inside the verification box for you.

**4. Confirm the payment and handle verification**

When the customer clicks your Pay button, save their email if it was not already sent on session creation, then call `checkout.confirm()`.

If the card issuer asks for a PIN, OTP, or billing address, Bachs displays the prompt inside your `#verification` box. The customer completes that prompt and clicks your **same Pay / Continue button** to call `checkout.confirm()` again.

```js theme={"dark"}
const form = document.querySelector("#checkout-form");
const payButton = document.querySelector("#pay-button");
const resendButton = document.querySelector("#resend-button");
const errorEl = document.querySelector("#payment-error");

function renderCheckout(state) {
  // Update button label during verification steps
  if (state.verification?.type === "pin") {
    payButton.textContent = "Submit PIN";
  } else if (state.verification?.type === "otp") {
    payButton.textContent = "Verify code";
  } else if (state.verification?.type === "address") {
    payButton.textContent = "Verify address";
  } else if (state.amount && state.amountCurrency) {
    payButton.textContent = `Pay ${state.amountCurrency} ${state.amount}`;
  }

  // Show a Resend button when the active verification step supports it
  resendButton.hidden = !state.verification?.canResend;
}

resendButton.addEventListener("click", async () => {
  errorEl.textContent = "";
  try {
    await checkout.resendVerification();
  } catch (err) {
    errorEl.textContent = err.message;
  }
});

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  errorEl.textContent = "";
  payButton.disabled = true;

  try {
    // Attach email if your server did not pass customer.email on creation.
    // Once an email is attached to the session, do not call updateEmail again.
    if (!checkout.email) {
      const email = document.querySelector("#buyer-email").value.trim();
      await checkout.updateEmail(email);
    }

    const result = await checkout.confirm();

    if (result.error) {
      errorEl.textContent = result.error.message;
      return;
    }

    if (result.paymentIntent?.status === "succeeded") {
      showOrderPendingConfirmation(checkout.chargeId);
      return;
    }

    if (result.paymentIntent?.status === "requires_action") {
      // The verification box now prompts for PIN, OTP, address, or 3DS.
      // Keep the button enabled so the customer can submit the next step.
      return;
    }

    if (result.status === "processing") {
      showProcessingState();
    }
  } catch (err) {
    errorEl.textContent = err.message;
  } finally {
    payButton.disabled = false;
  }
});

checkout.on("succeeded", (state) => {
  showOrderPendingConfirmation(state.chargeId);
});

checkout.on("failed", (state) => {
  errorEl.textContent = state.error?.message || "The payment failed. Please try again.";
});
```

### What `checkout.confirm()` can return

*Image: Interactive lifecycle diagram for checkout.confirm() showing the five possible return states: succeeded, requires\_action, processing, requires\_payment\_method, and error.*

| Result shape | Meaning | What your UI should do |
| - | - | - |
| `{ paymentIntent: { status: "succeeded", id } }` | Payment succeeded immediately. | Show a confirmation screen. Wait for your server webhook before fulfilling. |
| `{ paymentIntent: { status: "requires_action", action } }` | Extra verification is required (PIN, OTP, billing address, phone approval, or 3DS). | Keep the button active. For PIN, OTP, or address inside the verification box, the customer fills it in and clicks your button to call `checkout.confirm()` again. |
| `{ status: "processing", instructions? }` | Payment is waiting on bank transfer, crypto deposit, phone approval, or issuer settlement. | Render `instructions` (if present) or a waiting state, and listen for `succeeded` and `failed` events. |
| `{ status: "requires_payment_method" }` | A provider card form opened and still needs input. | Let the customer complete the mounted card form and submit again. |
| `{ error: { message, code?, field?, decline_code? } }` | Validation failed, price changed, or the payment was declined. | Display `error.message` and allow the customer to retry. |

**5. Handle redirects, reloads, and webhooks**

### Return page after 3DS or issuer redirects

Some card and wallet issuers redirect the customer's browser away from your page to complete verification, then return them to your `success_url` with two query parameters:

```text theme={"dark"}
https://shop.example.com/orders/order-123/return?checkout_id=chk_2N3o4P5q6R7s8T9u&redirect_status=succeeded
```

`redirect_status` is `"succeeded"`, `"processing"`, or `"failed"`. Treat it as a display hint only. On your return page, look up the order's `client_secret` from your server and either:

* Call `window.Bachs().retrieveCheckout(clientSecret)` to read the current status (`status`, `charge_id`, `payment_method`, `amount`, `currency`, `next_action`, `failure_message`), or
* Re-run `window.Bachs().initCheckout({ clientSecret })` to resume an in-progress checkout or let the customer retry after a failed attempt.

```js theme={"dark"}
const summary = await window.Bachs().retrieveCheckout(clientSecret);

if (summary.status === "succeeded") {
  showThankYou();
} else if (summary.status === "processing") {
  showStillProcessing();
} else {
  // Failed or requires another step: reload checkout so the customer can retry
  window.location.href = "/checkout";
}
```

### Fulfil the order from webhooks

Never fulfil an order from `checkout.confirm()`, the browser `succeeded` event, or `redirect_status` in the URL. A customer can close their tab after paying before your frontend finishes running.

Listen for [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) (check `data.payment_status === "paid"`) or [`collection.succeeded`](https://docs.bachs.io/guides/webhooks/events/collection-succeeded) on your backend. Verify the `X-Bachs-Signature-V2` header (`t=<unix>,v1=<hex>`, computed as HMAC-SHA256 of `<timestamp>.<raw_body>` with your endpoint signing secret) and deduplicate using the event `id`.

```json checkout.completed theme={"dark"}
{
  "id": "evt_3ab4e0d5d2",
  "type": "checkout.completed",
  "created_at": "2026-11-24T12:04:00Z",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "checkout_id": "chk_2N3o4P5q6R7s8T9u",
    "status": "completed",
    "mode": "payment",
    "payment_status": "paid",
    "amount": "12500.00",
    "currency": "NGN",
    "reference": "order-123",
    "charge": {
      "id": "ch_1a2b3c4d5e6f"
    }
  }
}
```

You can also check `GET /v1/checkout-sessions/{checkout_id}` or `GET /v1/payments/charges/{charge_id}` from your server at any time. For crypto, also listen for [`collection.underpaid`](https://docs.bachs.io/guides/webhooks/events/collection-underpaid) in case the buyer sends less than the expected amount. A bank transfer for less than the amount due does not send it: the transfer is refused and the money goes back to the buyer. Listen for `collection.failed` for failed payment attempts.

## Add other payment methods

Composable Elements supports cards in any currency, bank transfers, mobile money, and crypto. Use `checkout.paymentMethods` and `checkout.currencies` to render only the options available for the session.

> [tab] Card (all currencies)
>
> Use the single `card` box instead of split fields whenever you accept cards in currencies other than `NGN` (such as `USD`), or when you want one self-contained card input.
>
> Pass `fields: "never"` if your page already collects the customer's email and name.
>
> ```js theme={"dark"}
> await checkout.updateCurrency("USD");
> await checkout.updatePaymentMethod("card");
>
> const cardBox = checkout.create("card", { fields: "never" });
> const verification = checkout.create("verification");
>
> await cardBox.mount("#card-box");
> await verification.mount("#verification");
> ```
>
> When the customer switches away from cards to another payment method (such as bank transfer), call `cardBox.destroy()` first before calling `checkout.updatePaymentMethod(...)`. If they switch back to cards later, create and mount a fresh `card` box.

> [tab] Bank transfer
>
> You do not need to mount any Bachs box to accept bank transfers. Switch to `bank_transfer`, call `checkout.confirm()`, and render the returned account details in your own UI.
>
> ```js theme={"dark"}
> await checkout.updateCurrency("NGN");
> await checkout.updatePaymentMethod("bank_transfer");
>
> if (!checkout.email) {
>   await checkout.updateEmail(buyerEmail);
> }
>
> const result = await checkout.confirm();
> const info = result.instructions || checkout.instructions;
>
> if (info?.type === "bank_transfer") {
>   renderTransferDetails({
>     bank: info.bank,
>     accountNumber: info.accountNumber,
>     accountName: info.accountName,
>     amount: info.amount,
>     currency: info.currency,
>     expiresAt: info.expiresAt,
>   });
> }
> ```
>
> While waiting for the transfer, Bachs polls in the background and fires `checkout.on("succeeded", ...)` once funds arrive. You can wire these buttons on your transfer screen:
>
> * **"I have sent the money":** call `await checkout.markTransferSent()`. This notifies the provider where supported. It does not mean the transfer has settled; still wait for `succeeded` and your webhook.
> * **"Try another bank":** call `await checkout.switchBankAccount()` to request a different destination bank account (throws if no alternative bank is available).
> * **"Cancel and choose another method":** call `await checkout.cancelPayment()` before calling `checkout.updatePaymentMethod(...)`. Returns `false` if funds have already arrived or cancellation is no longer safe.

> [tab] Mobile money
>
> Mount a `verification` box first so OTP prompts and approval steps work, then let the customer pick their network from `checkout.networks` and enter their phone number with a `+` country code (for example, `+233241234567`).
>
> ```js theme={"dark"}
> const verification = checkout.create("verification");
> await verification.mount("#verification");
>
> await checkout.updateCurrency("GHS");
> await checkout.updatePaymentMethod("mobile_money");
>
> // Populate your <select> from checkout.networks: [{ value, label }, ...]
> await checkout.updateNetwork(selectedNetworkValue);
> await checkout.updatePhoneNumber("+233241234567");
>
> if (!checkout.email) {
>   await checkout.updateEmail(buyerEmail);
> }
>
> const result = await checkout.confirm();
>
> if (checkout.verification?.type === "phone") {
>   showMessage(
>     checkout.verification.message || "Approve the payment prompt on your phone."
>   );
> }
> ```
>
> If the wallet requires an OTP, the code input appears inside `#verification` and your customer submits it with `checkout.confirm()`. When `checkout.verification?.canResend` is `true`, let the customer trigger `await checkout.resendVerification()`.

> [tab] Crypto
>
> You do not need to mount any Bachs box to accept crypto. Select `crypto`, render the available assets from `checkout.cryptoAssets`, and display the deposit address and QR code returned after `checkout.confirm()`.
>
> ```js theme={"dark"}
> await checkout.updatePaymentMethod("crypto");
>
> // Populate your picker from checkout.cryptoAssets:
> // [{ code: "USDC_BASE", asset: "USDC", networkCode: "BASE", network: "Base" }, ...]
> await checkout.updateCryptoAsset(selectedAssetCode);
>
> if (!checkout.email) {
>   await checkout.updateEmail(buyerEmail);
> }
>
> const result = await checkout.confirm();
> const info = result.instructions || checkout.instructions;
>
> if (info?.type === "crypto") {
>   renderCryptoDeposit({
>     address: info.address,
>     asset: info.asset,
>     network: info.network,
>     amount: info.amount,
>     currency: info.currency,
>     memo: info.memo,
>     expiresAt: info.expiresAt,
>     qr: info.qr, // null, { kind: "image", src }, or { kind: "text", value }
>   });
> }
> ```
>
> Watch `checkout.cryptoDeposit` in your `change` listener to handle partial deposits or expiration:
>
> * `status`: `"awaiting_payment"`, `"partially_paid"`, or `"expired"`.
> * `amountReceived` and `amountRemaining`: decimal strings or `null`.
>
> If an address expires (`result.error?.code === "crypto_address_expired"`), ask the customer to generate a new deposit or call `await checkout.cancelPayment()` to choose another method.

## Switch payment methods and cancel an attempt

Reuse **one Checkout Session** while the customer chooses or switches payment methods. Do not create a new Checkout Session with the same `reference` when the customer picks another mode—Bachs rejects duplicate references while the open session is still active (up to 1 hour).

* **Before `checkout.confirm()`:** You can switch methods freely with `await checkout.updatePaymentMethod(nextMethod)`. If a `card` box is mounted and the customer switches away from cards, call `cardBox.destroy()` first.
* **After `checkout.confirm()` starts an attempt:** The session locks while that attempt is live (bank transfer account, crypto deposit address, mobile money prompt, card verification step, or an open provider card form). Calling `updatePaymentMethod()`, `updateCurrency()`, `updateNetwork()`, `updatePhoneNumber()`, or `updateCryptoAsset()` while locked throws **`"A payment is already under way."`**.

To let the customer go back and pick another method after an attempt has started, call `await checkout.cancelPayment()` first. This asks Bachs to verify on the server that money has not arrived and the card has not already been submitted to the bank, then retires the old attempt so reloading the page will not resurrect stale instructions or risk a double charge.

```js theme={"dark"}
async function switchPaymentMethod(nextMethod, { attemptStarted, cardBox }) {
  // 1. If a payment attempt is already under way, cancel it first.
  if (attemptStarted) {
    const cancelled = await checkout.cancelPayment();
    if (cancelled === false) {
      // Cancellation was refused (for example, funds arrived or a card is already
      // being processed by the bank). Keep the customer on the current screen.
      showError("This payment can no longer be cancelled.");
      return false;
    }
  }

  // 2. Tear down the mounted card box before leaving card.
  if (cardBox && nextMethod !== "card") {
    cardBox.destroy();
  }

  // 3. Switch to the new method on the same Checkout Session.
  await checkout.updatePaymentMethod(nextMethod);
  return true;
}
```

> [!NOTE]
>
> `checkout.cancelPayment()` returns `false` both when cancellation is refused (which also fires the `"error"` event) and when no attempt has started yet. Only call it—or treat `false` as a refusal—when you are leaving an active attempt.

## Customize verification controls and billing address (optional)

### Own the Resend and Cancel buttons

By default, the `verification` box renders its own **Resend code** and **Cancel** links inside the iframe during PIN, OTP, or address verification.

If you want to render and style those buttons on your own page instead, pass `{ actions: "never" }`:

```js theme={"dark"}
const verification = checkout.create("verification", { actions: "never" });
await verification.mount("#verification");
```

Then show your own Resend button whenever `checkout.verification?.canResend` is `true` (calling `await checkout.resendVerification()`), and wire your Cancel button to `await checkout.cancelPayment()`.

### Own the billing address verification form

Some card issuers require a billing address check (AVS) during payment. By default, the `verification` box collects those fields for you automatically.

If you prefer to render billing address inputs in your own UI, pass `{ address: "never" }` when creating the `verification` box (you can combine it with `actions: "never"`). PIN and OTP steps still stay inside the secure Bachs box.

```js theme={"dark"}
const verification = checkout.create("verification", { address: "never" });
await verification.mount("#verification");
```

When `checkout.verification?.type === "address"`, read `checkout.verification.fields` to see exactly which fields the issuer asked for (for example, `["city"]` or `["line1", "city", "state", "postalCode", "country"]`). Render only those inputs and pass their values into `checkout.confirm({ billingAddress })`:

```js theme={"dark"}
const result = await checkout.confirm({
  billingAddress: {
    line1: "14 Adeola Odeku Street",
    city: "Lagos",
    state: "LA",
    postalCode: "106104",
    country: "NG", // 2-letter ISO country code
  },
});

if (result.error?.code === "field_required") {
  // result.error.field identifies the missing field, e.g. "billingAddress.postalCode"
  highlightField(result.error.field, result.error.message);
}
```

> [!NOTE]
>
> Send only the fields listed in `checkout.verification.fields` (omit unused keys rather than sending `null`). The allowed keys are `line1`, `line2`, `city`, `state`, `postalCode`, and `country`.

## Match your design system

Pass `appearance` and `fonts` to `initCheckout()` to match your brand colors, fonts, corners, and dark mode across every mounted box.

```js theme={"dark"}
const checkout = await window.Bachs().initCheckout({
  clientSecret,
  fonts: [
    { cssSrc: "https://fonts.googleapis.com/css2?family=Inter:wght@400;500&display=swap" },
  ],
  appearance: {
    theme: "bachs", // "bachs" (default), "night", or "flat"
    labels: "above", // "above" (default) or "floating"
    inputs: "spaced", // "spaced" (default) or "condensed"
    variables: {
      colorPrimary: "#5266eb",
      colorText: "#111827",
      fontFamily: "Inter, system-ui, sans-serif",
      borderRadius: "8px",
    },
    rules: {
      ".Input": {
        backgroundColor: "#ffffff",
        border: "1px solid #d1d5db",
      },
      ".Input:focus": {
        borderColor: "#5266eb",
        boxShadow: "0 0 0 3px rgba(82, 102, 235, 0.15)",
      },
    },
  },
});
```

* Composable card, split card, and `verification` boxes have a transparent background by default so they sit directly on your page card.
* To toggle dark mode at runtime, call `checkout.updateAppearance({ theme: "night" })` (pass `undefined` to reset).
* The same `appearance` config styles the embedded USD card form. See [Style the embedded USD card form](https://docs.bachs.io/guides/checkout/elements-appearance.md#style-the-embedded-usd-card-form) for a ready-to-copy preset.
* For every variable, theme default, rule selector, allowed CSS property, custom font rule, and per-step override (`appearanceByType`), see [Style Bachs Elements (Appearance API)](https://docs.bachs.io/guides/checkout/elements-appearance.md).

## Alternative: drop-in Payment Element

If you want one prebuilt embedded widget that handles the method picker, form fields, and verification UI for you, use the standalone Payment Element instead of `initCheckout`.

```js theme={"dark"}
const bachs = window.Bachs();
const elements = bachs.elements({ clientSecret, appearance, fonts });

const payment = elements.create("payment", {
  layout: "tabs", // "accordion" (default) or "tabs"
  branding: "auto", // "auto" (default) or "never" to hide the "Secured by Bachs" footer
  defaultValues: {
    billingDetails: {
      email: "ngozi@example.com",
      name: "Ngozi Okafor",
      address: {
        line1: "14 Adeola Odeku Street",
        city: "Lagos",
        state: "LA",
        postal_code: "106104", // Note snake_case in defaultValues
        country: "NG",
      },
    },
  },
});

payment.on("ready", ({ amount, currency, available }) => {
  payButton.disabled = !available;
});

payment.mount("#payment-element");

payButton.addEventListener("click", async () => {
  const result = await bachs.confirmPayment({ elements });
  if (result.error) {
    showError(result.error.message);
  }
});
```

Pass `branding: "never"` to hide the **Secured by Bachs** footer in the Payment Element (supported on `elements.create("payment", { branding: "never" })`, `payment.update({ branding: "never" })`, and composable `checkout.create("payment", { branding: "never" })` / `checkout.createPaymentElement({ branding: "never" })`).

## SDK reference

### Checkout methods (`initCheckout`)

| Method | Description |
| - | - |
| `checkout.create(type, options?)` | Creates a composable box: `"cardNumber"`, `"cardExpiry"`, `"cardCvc"`, `"card"`, `"verification"`, or `"payment"`. One box per type is allowed. |
| `checkout.on(event, callback)` | Subscribes to `"change"`, `"processing"`, `"succeeded"`, `"failed"`, `"error"`, or `"appearancewarning"`. Returns an unsubscribe function. |
| `checkout.updateEmail(email)` | Saves the customer email before confirming. Required if not set on session creation. Cannot overwrite an already-attached email. |
| `checkout.updateName(name)` | Saves the customer name. |
| `checkout.updateCurrency(code)` | Switches the payment currency (for example, `"NGN"` or `"USD"`). |
| `checkout.updatePaymentMethod(method)` | Switches the active method family: `"card"`, `"bank_transfer"`, `"mobile_money"`, or `"crypto"`. |
| `checkout.updateNetwork(value)` | Selects a mobile money network using a `value` from `checkout.networks`. |
| `checkout.updatePhoneNumber(phone)` | Sets the mobile money phone number (must include `+` country code). |
| `checkout.updateCryptoAsset(code)` | Selects a crypto asset using a `code` from `checkout.cryptoAssets`. |
| `checkout.confirm(options?)` | Submits the payment or the active verification step. Accepts `{ billingAddress }` during a custom AVS step. |
| `checkout.resendVerification()` | Resends an OTP or phone approval prompt when `checkout.verification.canResend` is `true`. |
| `checkout.markTransferSent()` | Records that the customer clicked "I have sent the money" on a processing bank transfer. |
| `checkout.switchBankAccount()` | Requests an alternative destination bank account for a bank transfer. |
| `checkout.cancelPayment()` | Cancels an in-progress attempt when still safe so the customer can call `updatePaymentMethod()` or `updateCurrency()`. Returns `false` if cancellation is refused (emitting `"error"`) or if no attempt is active. |
| `checkout.updateAppearance(next)` | Replaces shared appearance across all mounted boxes synchronously. Pass `undefined` to reset. |
| `checkout.destroy()` | Tears down the checkout instance and every mounted box. |

### Box methods

Each object returned by `checkout.create(...)` provides:

| Method | Description |
| - | - |
| `box.mount(selectorOrNode)` | Mounts the iframe inside a CSS selector or DOM element (replaces any existing child nodes). Returns a Promise. |
| `box.focus()` | Focuses the first input inside the box. Returns a Promise. |
| `box.on(event, callback)` | Subscribes to box events (`"change"` on split card fields). Returns an unsubscribe function. |
| `box.destroy()` | Permanently removes the box. Create a new box if you need to mount it again. |

## Security and Content Security Policy (CSP)

* **Sensitive inputs stay off your page.** Card numbers, expiry dates, CVCs, PINs, and OTPs are entered inside Bachs or provider iframes. Your JavaScript cannot read raw card values.
* **CSP headers.** If your site sets a Content Security Policy, allow the Bachs checkout host in both `script-src` and `frame-src`:
  * **Sandbox:** `https://sandbox-checkout.bachs.io`
  * **Live:** `https://checkout.bachs.io`
* **No domain allowlist needed.** You do not need to register your frontend domain with Bachs to embed Elements.

## Go live

When you are ready to move from sandbox to production, update three values:

| Setting | Sandbox | Live |
| - | - | - |
| API base URL (server) | `https://sandbox-api.bachs.io` | `https://api.bachs.io` |
| Secret key (server) | `sk_sandbox_...` | `sk_live_...` |
| Elements script URL (browser) | `https://sandbox-checkout.bachs.io/v1/bachs.js` | `https://checkout.bachs.io/v1/bachs.js` |

Your frontend JavaScript code does not change between sandbox and live.

## Troubleshooting

> [accordion] window\.Bachs is not a function, or overlay methods fail
>
> You likely loaded `/v1/bachs.js` and the older `/bachs.js` overlay script on the same page, or loaded `/v1/bachs.js` with `type="module"`. Load only `/v1/bachs.js` using a plain `<script src="..."></script>` tag.

> [accordion] Split card fields fail to mount or confirm
>
> Split fields (`cardNumber`, `cardExpiry`, `cardCvc`) require the session to support `NGN` card payments, the active currency to be `"NGN"`, all three boxes to be mounted, and a `verification` box mounted before calling `checkout.confirm()`. For `USD` or other card currencies, use `checkout.create("card")` instead.

> [accordion] Cannot switch payment method after mounting the card box
>
> The `card` box owns card selection while mounted. Call `cardBox.destroy()` first, then call `await checkout.updatePaymentMethod(...)`.

> [accordion] A payment is already under way when switching payment methods or currency
>
> Once `checkout.confirm()` starts a payment (bank transfer instructions, crypto address, mobile money prompt, card verification, or provider card form), the session locks until that attempt finishes or is cancelled. Call `await checkout.cancelPayment()` when the customer goes back before calling `checkout.updatePaymentMethod(...)` or `checkout.updateCurrency(...)` (and call `cardBox.destroy()` first if leaving a mounted `card` box). If `cancelPayment()` returns `false`, the attempt can no longer be cancelled safely. Always reuse the same Checkout Session when switching methods rather than creating a new session with the same `reference`.

> [accordion] Email update is rejected
>
> If your server already attached `customer.email` when creating the session, or you already saved an email once, the backend does not allow changing it on the same session. Check `if (!checkout.email)` before calling `checkout.updateEmail(...)`.

> [accordion] Billing address returns field\_required on postal code
>
> In `checkout.confirm({ billingAddress })`, the key is camelCase: `postalCode`. (The standalone Payment Element's `defaultValues.billingDetails.address` uses `postal_code`.) Also ensure `country` is a 2-letter uppercase ISO code such as `"NG"`, and omit any field not listed in `checkout.verification.fields`.

> [accordion] Too many PIN or OTP attempts
>
> Each payment attempt allows up to 3 PIN submissions, 5 OTP submissions, and 3 OTP resends. If a customer hits the limit, cancel or let the attempt fail and start a new attempt on the open session.

## Next steps

* [Accept payments in mobile apps with Bachs Elements](https://docs.bachs.io/guides/checkout/elements-mobile.md): Payment Sheet, Inline Elements, and Card Box for iOS, Android, Flutter, and React Native.
* [Style Bachs Elements (Appearance API)](https://docs.bachs.io/guides/checkout/elements-appearance.md): themes, variables, CSS rules, custom fonts, and per-step styling.
* [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md): learn more about Checkout Sessions, carts, and pricing options.
* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md): verify `X-Bachs-Signature-V2` and handle `checkout.completed` and `collection.succeeded`.
* [The checkout session object](https://docs.bachs.io/api-reference/checkout-sessions/object.md): inspect every request and response field on Checkout Sessions.
* [Add an overlay checkout](https://docs.bachs.io/guides/checkout/overlay-checkout.md): compare Elements with the modal overlay checkout.
* [Sandbox](https://docs.bachs.io/integrate/sandbox.md): test payments and webhooks without moving real money.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.