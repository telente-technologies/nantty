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

# Style Bachs Elements (Appearance API)

> Customize themes, variables, CSS rules, and custom fonts across Bachs Composable Elements and the drop-in Payment Element.

Use the Appearance API to match Bachs Elements to your site's colors, typography, spacing, and dark mode. Pass `appearance` and `fonts` once when you initialize checkout, then override individual boxes or verification steps where needed.

The API has three layers, from fastest to most granular:

1. **Presets (`theme`, `labels`, `inputs`):** Pick a base theme (`bachs`, `night`, or `flat`), label style, and input density.
2. **Variables (`variables`):** Override shared tokens such as primary color, text color, font family, spacing, and border radius.
3. **Rules (`rules`):** Target specific UI parts (such as `.Input:focus` or `.Label`) with allowlisted CSS declarations.

## Visual map: what each token controls

Pick a variable or a rule to see which part of the form it styles. Change the value to try it, and your config builds up underneath, ready to copy.

## Interactive playground

Pick what you mount (**Payment Element**, **Card box**, or **Split card fields**), then switch between **Setup**, **Variables**, and **Rules** to customize themes, colors, corners, and selector rules with live spotlighting. Open **Vanilla JS** or **React** to copy the full config.

*Image: An interactive Bachs Elements playground. Pick what to mount (Payment Element, Card box, or Split card fields), customize Setup, Variables, and Rules with live preview highlighting, and copy the generated Vanilla JS or React code.*

## Real-world styled examples

Try **Lagoon Line** and **Ember Supper Club** for custom fonts and field styles, **Crypto checkout** for a merchant-rendered flow, or **USD Card** to switch between six presets for the embedded card form. Open **Code** to copy the active configuration.

*Four Bachs Elements checkout examples show Lagoon Line with custom split card fields, Ember Supper Club with editorial styling, Crypto checkout with merchant-rendered deposit instructions, and USD Card with six Appearance presets. Each USD preset styles the embedded form surface, email, card and billing fields, selected control, and Pay button. The Code view shows the selected preset's configuration.*

## Starter recipes

Copy a preset into `initCheckout({ clientSecret, appearance })` (or `bachs.elements({ clientSecret, appearance })`) and adjust the hex values to match your brand.

> [tab] Light brand
>
> ```js theme={"dark"}
> const checkout = await window.Bachs().initCheckout({
>   clientSecret,
>   fonts: [
>     { cssSrc: "https://fonts.googleapis.com/css2?family=Inter:wght@400;500&display=swap" },
>   ],
>   appearance: {
>     theme: "bachs",
>     labels: "above",
>     inputs: "spaced",
>     variables: {
>       colorPrimary: "#5266eb",
>       colorText: "#111827",
>       colorTextSecondary: "#6b7280",
>       colorDanger: "#dc2626",
>       fontFamily: "Inter, system-ui, sans-serif",
>       fontSizeBase: "15px",
>       borderRadius: "8px",
>     },
>     rules: {
>       ".Input": {
>         backgroundColor: "#ffffff",
>         border: "1px solid #d1d5db",
>         padding: "10px 12px",
>       },
>       ".Input:focus": {
>         borderColor: "#5266eb",
>         boxShadow: "0 0 0 3px rgba(82, 102, 235, 0.16)",
>       },
>       ".Input--invalid": {
>         borderColor: "#dc2626",
>       },
>     },
>   },
> });
> ```

> [tab] Dark mode
>
> ```js theme={"dark"}
> const checkout = await window.Bachs().initCheckout({
>   clientSecret,
>   appearance: {
>     theme: "night",
>     variables: {
>       colorPrimary: "#60a5fa",
>       colorBackground: "#111827",
>       colorText: "#f9fafb",
>       colorTextSecondary: "#9ca3af",
>       colorDanger: "#f87171",
>       borderRadius: "8px",
>     },
>     rules: {
>       ".Input": {
>         backgroundColor: "#1f2937",
>         border: "1px solid #374151",
>       },
>       ".Input:focus": {
>         borderColor: "#60a5fa",
>         boxShadow: "0 0 0 3px rgba(96, 165, 250, 0.2)",
>       },
>     },
>   },
> });
> ```

> [tab] Flat minimal
>
> ```js theme={"dark"}
> const checkout = await window.Bachs().initCheckout({
>   clientSecret,
>   appearance: {
>     theme: "flat",
>     labels: "floating",
>     inputs: "condensed",
>     variables: {
>       colorPrimary: "#111827",
>       borderRadius: "2px",
>     },
>     rules: {
>       ".Input": {
>         backgroundColor: "#f3f4f6",
>         border: "1px solid transparent",
>       },
>       ".Input:focus": {
>         backgroundColor: "#ffffff",
>         borderColor: "#111827",
>       },
>     },
>   },
> });
> ```

> [tab] Transparent card
>
> ```js theme={"dark"}
> // Composable card, split card, and verification boxes already use a
> // transparent canvas by default. Add colorBackground: "transparent" if
> // you also want the Payment Element canvas to show your page behind it.
> const checkout = await window.Bachs().initCheckout({
>   clientSecret,
>   appearance: {
>     theme: "bachs",
>     variables: {
>       colorBackground: "transparent",
>       colorPrimary: "#0f766e",
>       borderRadius: "10px",
>     },
>     rules: {
>       ".Input": {
>         backgroundColor: "#ffffff",
>         border: "1px solid #cbd5e1",
>       },
>     },
>   },
> });
> ```

## Top-level options

All top-level option values are case-sensitive. If you pass an unsupported value, Bachs logs a warning and falls back to the default.

| Option | Values | Default | Behavior |
| - | - | - | - |
| `theme` | `"bachs"`, `"night"`, `"flat"` | `"bachs"` | `"bachs"` is the standard light theme. `"night"` switches to a dark palette. `"flat"` uses a light `#fafafa` surface, `2px` radius, tighter spacing, and removes default box shadows on inputs and method cards. |
| `labels` | `"above"`, `"floating"` | `"above"` | `"above"` places labels above each input. `"floating"` positions labels inside the top of the input box (`12px` text) and adds top padding inside the field. |
| `inputs` | `"spaced"`, `"condensed"` | `"spaced"` | `"spaced"` uses standard `42px` input height. `"condensed"` reduces input height to `36px` with tighter vertical padding. |

> [!NOTE]
>
> Elements does not auto-detect `prefers-color-scheme`. When your user toggles dark mode, call `checkout.updateAppearance({ theme: "night" })` (or your light config) to keep the fields in sync.

## Variables

Variables control the base colors, typography, spacing, and focus styles across every box. Set only the keys you want to change; everything else inherits from the selected `theme`.

| Variable | `bachs` default | `night` default | `flat` default | Format and effect |
| - | - | - | - | - |
| `colorPrimary` | `#2f4bf5` | `#5279ff` | `#2f4bf5` | Color. Brand accent, focus borders, selected method highlight, and default focus ring color (unless `focusBoxShadow` is set). |
| `colorBackground` | `#ffffff` | `#181818` | `#fafafa` | Color or `"transparent"`. Frame canvas, input and menu surfaces, and baseline color used for contrast checks. |
| `colorText` | `#141414` | `#ededed` | `#141414` | Color. Primary text and primary button fill. Default foreground color for rules. |
| `colorTextSecondary` | `#505050` | `#b0b0b0` | `#505050` | Color. Secondary copy, inactive accordion headers, and floating labels. |
| `colorTextPlaceholder` | `#a8a8a8` | `#5c5c5c` | `#a8a8a8` | Color. Input placeholder text (checked for 4.5:1 contrast when set). |
| `colorDanger` | `#c8283a` | `#f0616f` | `#c8283a` | Color. Error messages, invalid borders, and invalid focus rings. Default foreground color for `.Error` rules. |
| `colorSuccess` | `#12804a` | `#3fb97a` | `#12804a` | Color. Success states and progress accents. |
| `colorIcon` | `#7b7b7b` | `#848484` | `#7b7b7b` | Color. Muted icon color and field adornments. |
| `fontFamily` | `'Plus Jakarta Sans', ui-sans-serif, system-ui, -apple-system, 'Segoe UI', sans-serif` | Same | Same | Comma-separated font stack. Sets the default font for the frame. |
| `fontSizeBase` | `14px` | `14px` | `14px` | Lowercase `px` value between `12px` and `28px`. Sets base text size and input/accordion text size. |
| `fontWeightNormal` | `400` | `400` | `400` | Valid CSS `font-weight`. Sets input text weight when explicitly supplied. |
| `fontWeightMedium` | `550` | `550` | `550` | Valid CSS `font-weight`. Sets field label and payment method title weight. |
| `fontLineHeight` | `1.45` | `1.45` | `1.45` | Unitless number between `1.15` and `2.5`. Sets inherited line height. |
| `spacingUnit` | `4px` | `4px` | `3px` | Single `px` value (`0` to `24px`). Scales accordion content padding. |
| `gridRowSpacing` | `16px` | `16px` | `12px` | Single `px` value (`0` to `24px`). Controls vertical spacing between quotes, blocks, and form fields. |
| `gridColumnSpacing` | `12px` | `12px` | `12px` | Single `px` value (`0` to `24px`). Controls horizontal gap between expiry and CVC in grouped card fields. |
| `tabSpacing` | `8px` | `8px` | `4px` | Single `px` value (`0` to `24px`). Gap between payment method tabs in the standalone tabs layout. |
| `borderRadius` | `4px` | `4px` | `2px` | One to four space-separated `px` values (`0` to `24px`). Controls corners on inputs, panels, and menus. |
| `focusBoxShadow` | `0 0 0 3px rgb(47 75 245 / 22%)` | Same | Same | Valid CSS `box-shadow` for focused inputs and tabs. |
| `focusOutline` | `0` | `0` | `0` | Valid CSS `outline` applied on `:focus-visible` inputs when explicitly supplied. |

### Transparent backgrounds

* **Composable boxes (`cardNumber`, `cardExpiry`, `cardCvc`, `card`, `verification`):** Transparent by default so they sit directly on your page or card background without a white rectangle around them.
* **Payment Element (`payment`):** Uses an opaque theme background by default. Set `variables.colorBackground: "transparent"` to make its canvas see-through while keeping solid input fills.
* **Explicit solid colors:** Passing any valid opaque color in `variables.colorBackground` paints the entire iframe canvas with that color. To keep the canvas transparent and color only the fields, leave `colorBackground` unset (or `"transparent"`) and set `backgroundColor` in a `.Input` rule.

## Rules

Use `rules` to style specific parts of the UI in particular states. Keys are selectors and values are objects of CSS declarations (camelCase such as `backgroundColor` or kebab-case such as `background-color`).

```js theme={"dark"}
rules: {
  ".Input": {
    backgroundColor: "#ffffff",
    border: "1px solid #d1d5db",
    borderRadius: "8px",
  },
  ".Input:hover": {
    borderColor: "#9ca3af",
  },
  ".Input:focus": {
    borderColor: "#5266eb",
    boxShadow: "0 0 0 3px rgba(82, 102, 235, 0.16)",
  },
  ".Input--invalid": {
    borderColor: "#dc2626",
  },
  ".Input--invalid:focus": {
    boxShadow: "0 0 0 3px rgba(220, 38, 38, 0.16)",
  },
  ".Label": {
    fontSize: "13px",
    fontWeight: "500",
    marginBottom: "6px",
  },
}
```

### Selector syntax

Every selector must match `.Part`, an optional state modifier, and an optional pseudo-class, in that exact order:

```text theme={"dark"}
.<Part>[--selected | --invalid | --empty][:hover | :focus | :disabled]
```

* Up to **100 selectors** are evaluated per rules object (entries past 100 are skipped).
* Comma-separated selectors, descendant combinators (spaces or `>`), attribute selectors, multiple modifiers, and pseudo-elements (`::placeholder`) are rejected.
* Modifiers match state on that exact element (`--selected` for active tabs/accordion items, `--invalid` for fields with validation errors, `--empty` for empty inputs).

### Inputs and labels

| Class name | States | Pseudo-classes | Rendered in |
| - | - | - | - |
| `.Label` | — | — | Split card fields, `card`, `verification` (PIN and address), `payment` |
| `.Input` | `--invalid`, `--empty` | `:hover`, `:focus`, `:disabled` | Split card fields, `card`, `verification`, `payment` |
| `.Error` | — | — | Split card fields, `card`, `verification`, `payment` |

### Tabs and accordion

| Class name | States | Pseudo-classes | Rendered in |
| - | - | - | - |
| `.Block` | — | — | `card`, `payment` |
| `.AccordionItem` | `--selected` | — | `payment` (accordion layout) |
| `.Tab` | `--selected` | `:hover`, `:focus`, `:disabled` | `payment` (tabs and accordion layouts) |
| `.TabIcon` | `--selected` | `:hover` | `payment` |
| `.TabLabel` | `--selected` | `:hover` | `payment` |

### Currency and quote

| Class name | States | Pseudo-classes | Rendered in |
| - | - | - | - |
| `.CurrencyPicker` | — | `:hover`, `:focus`, `:disabled` | Standalone `payment` |
| `.Quote` | — | — | Standalone `payment` |
| `.QuoteAmount` | — | — | Standalone `payment` |
| `.QuoteTimer` | — | — | Standalone `payment` |
| `.QuoteRate` | — | — | Standalone `payment` |

### Instructions, notices, and loading

| Class name | States | Pseudo-classes | Rendered in |
| - | - | - | - |
| `.Instructions` | — | — | `card` (pending), `payment` |
| `.CopyButton` | — | `:hover`, `:focus`, `:disabled` | `payment` |
| `.Notice` | — | — | `payment` |
| `.Spinner` | — | — | `card` (pending), `payment` |

### Allowed CSS properties

Only visual properties are allowed inside `rules`. Layout and positioning properties (`display`, `position`, `width`, `height`, `gap`, `transform`, `animation`, `z-index`, `background-image`, and CSS `var(...)`) are rejected.

| Category | Allowed properties (camelCase or kebab-case) |
| - | - |
| **Colors** | `color`, `background-color` |
| **Borders and shadows** | `border`, `border-color`, `border-width`, `border-style` (and `-top`, `-right`, `-bottom`, `-left` variants), `border-radius` (and corner variants), `box-shadow` |
| **Spacing** | `padding`, `margin` (and `-top`, `-right`, `-bottom`, `-left`, `-block`, `-inline` variants) |
| **Typography** | `font-family`, `font-size`, `font-weight`, `font-style`, `font-variant`, `letter-spacing`, `line-height`, `text-transform`, `text-decoration`, `text-decoration-line`, `text-decoration-style`, `text-decoration-color`, `text-decoration-thickness` |
| **Focus and effects** | `outline`, `outline-color`, `outline-width`, `outline-style`, `outline-offset`, `opacity`, `transition` |

### Value limits and readability safeguards

To keep payment inputs legible and tamper-resistant, Bachs validates every declaration before applying it:

* **One bad property drops the entire selector rule.** If `.Input` contains three valid properties and one unsupported property (such as `display: "flex"`), the whole `.Input` rule is skipped and an `appearancewarning` is emitted. Other selectors still apply.
* **Length limits:** Use lowercase `px` values (percentages and `calc()` / `clamp()` are rejected). Border widths cap at `4px`; padding, margin, and border radius accept `0` to `24px`; font size accepts `12px` to `28px`; letter spacing accepts `-0.5px` to `3px`; line height is unitless `1.15` to `2.5`; opacity accepts `0.5` to `1`.
* **Transitions:** Accepts `"none"` or comma-separated `border-color`, `outline-color`, or `box-shadow` transitions with a duration from `1ms` to `500ms` and standard easing (`linear`, `ease`, `ease-in`, `ease-out`, `ease-in-out`). For example: `"border-color 150ms ease, box-shadow 150ms ease"`.
* **Solid colors only for text and fill:** `color` and `background-color` must be opaque colors (hex, named color, `rgb()`, or `hsl()`). Alpha transparency is supported inside shorthands such as `box-shadow` and `border`.
* **Automatic 4.5:1 contrast adjustment:** Whenever you set `color` or `background-color` in variables or rules, Bachs checks contrast against a 4.5:1 ratio and automatically lightens or darkens the foreground color if contrast is too low. The background color is preserved.
* **Protected fields:** On `Block`, `Input`, `Label`, `CurrencyPicker`, `Quote*`, and `Instructions`, Bachs rejects `opacity` below `1`, `inset` box shadows, negative `outline-offset`, and `line-through` or `blink` text decorations. On `.Label` and `.Quote*` rules, custom `font-family` values are restricted to generic families (`system-ui`, `sans-serif`, `serif`, `monospace`), so set your custom font globally via `variables.fontFamily` instead.

## Custom fonts

Pass up to **8** entries in the `fonts` array when calling `initCheckout()` or `elements()`. Fonts are loaded inside the Bachs iframes, and you still need to set `variables.fontFamily` to apply them.

```js Google Fonts theme={"dark"}
const checkout = await window.Bachs().initCheckout({
  clientSecret,
  fonts: [
    {
      cssSrc: "https://fonts.googleapis.com/css2?family=DM+Sans:wght@400;500&display=swap",
    },
  ],
  appearance: {
    variables: {
      fontFamily: "'DM Sans', system-ui, sans-serif",
    },
  },
});
```

```js Self-hosted font files theme={"dark"}
const checkout = await window.Bachs().initCheckout({
  clientSecret,
  fonts: [
    {
      family: "Brand Sans",
      src: "url(https://cdn.example.com/fonts/brand-sans-400.woff2)",
      weight: "400",
      style: "normal",
    },
    {
      family: "Brand Sans",
      src: "url(https://cdn.example.com/fonts/brand-sans-500.woff2)",
      weight: "500",
      style: "normal",
    },
  ],
  appearance: {
    variables: {
      fontFamily: "'Brand Sans', system-ui, sans-serif",
    },
  },
});
```

### Font requirements

* **`cssSrc`:** Must be an HTTPS URL on `https://fonts.googleapis.com/css` or `https://fonts.googleapis.com/css2`.
* **Direct `{ family, src, weight?, style? }`:**
  * `src` must wrap a single HTTPS URL inside `url(...)` with no `format(...)` suffix or `local()`.
  * `weight` defaults to `"400"` and accepts `"normal"`, `"bold"`, or `100` to `900` in steps of `100`.
  * `style` defaults to `"normal"` and accepts `"normal"`, `"italic"`, or `"oblique"`.
  * `family` cannot shadow built-in system or Bachs font names (such as `system-ui`, `sans-serif`, `Plus Jakarta Sans`, or `Segoe UI`).
* **CORS on self-hosted fonts:** Because fonts load inside the Bachs iframe, your font server must send an `Access-Control-Allow-Origin` header allowing the Bachs checkout origin (`https://sandbox-checkout.bachs.io` in sandbox, `https://checkout.bachs.io` in live, or `*`). Allowing only your merchant site origin will fail inside the iframe.

## Precedence, per-box overrides, and live updates

In Composable Elements, appearance merges in three layers (later layers win):

1. **Shared checkout appearance** set in `initCheckout({ appearance })` or updated with `checkout.updateAppearance(next)`.
2. **Per-box override** set in `checkout.create(type, { appearance })`.
3. **Per-verification-step override** set in `checkout.create("verification", { appearanceByType: { pin, otp, address } })`.

```js theme={"dark"}
// 1. Shared base theme for all boxes
const checkout = await window.Bachs().initCheckout({
  clientSecret,
  appearance: {
    theme: "bachs",
    variables: { colorPrimary: "#5266eb", borderRadius: "8px" },
  },
});

// 2. Override a specific box
const cardNumber = checkout.create("cardNumber", {
  appearance: {
    rules: {
      ".Input": { letterSpacing: "0.5px" },
    },
  },
});

// 3. Customize individual verification screens (pin, otp, address)
const verification = checkout.create("verification", {
  appearanceByType: {
    pin: {
      variables: { borderRadius: "10px" },
    },
    otp: {
      rules: {
        ".Input": { letterSpacing: "2px" },
      },
    },
  },
});

// 4. Switch themes at runtime (for example, dark mode toggle)
// Replaces the shared base while keeping per-box and per-step overrides.
// Pass undefined to reset the shared base to defaults.
checkout.updateAppearance({ theme: "night" });
```

> [!NOTE]
>
> For the standalone Payment Element, call `elements.update({ appearance })` or `payment.update({ appearance, layout })` to update styles at runtime. Pass `appearance: undefined` to reset to defaults. Fonts cannot be changed after initialization on either API.

## Debugging warnings and provider fields

### Listen for `appearancewarning`

During development, subscribe to `appearancewarning` so you immediately see rejected selectors, unsupported properties, contrast adjustments, or font load failures.

```js Composable Elements theme={"dark"}
// Emitted on the checkout object (not individual boxes)
checkout.on("appearancewarning", ({ warnings, boxId }) => {
  console.warn(`Appearance warnings on ${boxId}:`, warnings);
});
```

```js Standalone Payment Element theme={"dark"}
payment.on("appearancewarning", ({ warnings }) => {
  if (warnings.length > 0) {
    console.warn("Appearance warnings:", warnings);
  }
});
```

## Style the embedded USD card form

The same `appearance` configuration you pass to `initCheckout({ clientSecret, appearance })` automatically styles the embedded USD card form when you mount a single `card` box.

| Appearance setting | Embedded card form behavior |
| - | - |
| `theme`, `colorBackground`, `.Block` | Choose a light theme (`bachs` or `flat`) or dark theme (`night`). An opaque `colorBackground` carries through the card box and embedded checkout surface. Use `.Block` to override the payment panel fill or border. |
| `colorPrimary` | Colors the embedded Pay button and selected controls. Bachs picks light or dark button text automatically. |
| `colorText`, `colorTextSecondary`, `colorDanger`, `colorSuccess` | Set primary and secondary text colors and the accents for validation and success states. Status accents may map to the closest available shade. |
| `borderRadius`, `fontFamily`, `fontSizeBase` | Set the corners and base typography for the form. |
| `.Input`, `.Input:focus`, `.Input--invalid` | Tint email, card, and billing fields with `.Input`. Set field border colors and use focus and invalid rules to style card field states. |
| `.Label`, `.Error` | Style field labels and validation messages. |

Crimson Studio pairs a rose surface with tinted fields and a deep red Pay button. Mount it into `#card-box` and `#verification` in your checkout page.

```js theme={"dark"}
const appearance = {
  theme: "bachs",
  variables: {
    colorBackground: "#fff1f2",
    colorPrimary: "#be123c",
    colorText: "#4c0519",
    colorTextSecondary: "#794352",
    colorTextPlaceholder: "#794352",
    colorDanger: "#b42318",
    colorSuccess: "#166534",
    borderRadius: "8px",
    fontFamily: "system-ui, sans-serif",
    fontSizeBase: "14px",
  },
  rules: {
    ".Block": { backgroundColor: "#fff1f2", borderColor: "#e9a5b3" },
    ".Label": { fontWeight: "600" },
    ".Input": { backgroundColor: "#ffe4e6", borderColor: "#e9a5b3" },
    ".Input:focus": { borderColor: "#be123c", outline: "2px solid #be123c" },
    ".Input--invalid": { borderColor: "#b42318" },
    ".Error": { color: "#b42318" },
  },
};

const checkout = await window.Bachs().initCheckout({ clientSecret, appearance });

await checkout.updateCurrency("USD");
await checkout.updatePaymentMethod("card");
await checkout.create("card").mount("#card-box");
await checkout.create("verification").mount("#verification");
```

To switch presets on a mounted checkout, pass the full new config to `checkout.updateAppearance(nextAppearance)`.

The secure card frame manages spacing and padding within grouped card and billing fields so they stay aligned. Isolated frames may restrict external font stylesheets. If a custom font is unavailable, the frame uses the next available font in your `fontFamily` stack.

## Next steps

* [Build a custom checkout with Bachs Elements](https://docs.bachs.io/guides/checkout/elements.md): full end-to-end integration guide for Composable Elements and the drop-in Payment Element.
* [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md): server-side Checkout Sessions creation and pricing options.
* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md): verify payment events before fulfilling orders.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.