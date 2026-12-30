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

# Create a checkout session

> Create a product-based checkout session



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/checkout-sessions
openapi: 3.0.3
info:
  title: Bachs API
  version: 1.0.0
  description: >-
    The Bachs API lets you accept payments, manage subscriptions, and move money
    across African markets.


    - **Authentication:** pass your secret key as `Authorization: Bearer
    sk_...`. See [Authentication](/authentication) for keys, scopes, and sandbox
    vs production.

    - **Errors:** errors use `detail` and `error_code`; `doc_url` and
    field-level `errors` are optional. See [Errors](/errors).

    - **Pagination:** list endpoints return `{ items, pagination }`. See
    [Pagination](/guides/pagination).

    - **Idempotency:** use `Idempotency-Key` on public `POST` and `PATCH`;
    reconcile uncertain write outcomes before retrying. See
    [Idempotency](/guides/idempotency).

    - **Base URLs and rate limits:** see the
    [Introduction](/api-reference/overview).
  contact:
    name: Bachs Support
    url: https://bachs.io
servers:
  - url: https://api.bachs.io
    description: Production
  - url: https://sandbox-api.bachs.io
    description: Sandbox
security:
  - ApiKeyAuth: []
tags:
  - name: Payments
    description: Accept payments from customers
  - name: Refunds
    description: Create and manage customer refunds
  - name: Disputes
    description: Respond to chargebacks and manage dispute evidence
  - name: Balances
    description: View balances and account information
  - name: Conversions
    description: Quote, execute, and query currency conversions
  - name: Payouts
    description: Withdraw funds to external accounts
  - name: Webhooks
    description: Receive real-time payment notifications
  - name: Authentication
    description: API key management and authentication
  - name: Customers
    description: Create and manage customers
  - name: Products
    description: Define and manage your billing catalog
  - name: Product Groups
    description: Bundle products for multi-plan checkout
  - name: Media
    description: Upload files and get an upload_id to attach to products
  - name: Checkouts
    description: Create and manage API-driven checkouts without products
  - name: Subscriptions
    description: >-
      Recurring billing. Subscriptions are created through checkout; manage them
      here.
  - name: Customer sessions
    description: >-
      Open a hosted portal session so a customer can manage their own
      subscriptions, invoices and cards.
  - name: Accounts
    description: >-
      Create the accounts your platform onboards, request their capabilities,
      walk them through their requirements, and read what they still owe.
  - name: Requests for information
    description: >-
      Read and answer the questions our team asks an account when it needs
      something that is not a requirement.
  - name: Identity checks
    description: >-
      Get the links people use to do their own identity check, and read where
      the representative's check stands.
  - name: Transfers
    description: Move funds between your platform and the accounts you own.
  - name: Platform Fees
    description: Read the platform's cut of an account's sale.
  - name: Virtual Accounts
    description: Create and read fixed bank account numbers for receiving deposits.
  - name: Files
paths:
  /v1/checkout-sessions:
    post:
      tags:
        - Checkout Sessions
      summary: Create a checkout session
      description: Create a product-based checkout session
      operationId: createCheckoutSession
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateCheckoutSessionRequest'
            example:
              customer:
                email: customer@example.com
                name: John Doe
              product_cart:
                - product_id: prod_abc123
              payment_method_types:
                - USD_CARD
                - NGN_BANK_TRANSFER
      responses:
        '201':
          description: Success - Checkout session created successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CreateCheckoutSessionResponse'
              example:
                checkout_id: chk_1M2N3o4P5q6R7s8T
                checkout_url: https://checkout.bachs.io/c/Tb5rHn8YkQ2vXpL
                status: open
                expires_at: '2026-01-24T15:30:00.000Z'
                created_at: '2026-01-24T14:30:00.000Z'
                reference: order_9876
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '404':
          $ref: '#/components/responses/NotFound'
        '429':
          $ref: '#/components/responses/TooManyRequests'
        '500':
          $ref: '#/components/responses/InternalServerError'
      security:
        - ApiKeyAuth: []
components:
  schemas:
    CreateCheckoutSessionRequest:
      type: object
      oneOf:
        - required:
            - product_cart
          description: >-
            Checkout with a cart of catalog products (each item may override its
            price via `pricing`).
        - required:
            - pricing
          description: Pure checkout with a raw amount and currency, no products.
      properties:
        billing_currency:
          type: string
          nullable: true
          description: >-
            The currency checkout opens in. The customer can still switch to
            another currency the checkout offers. If omitted, defaults to the
            product pricing currency.
          example: USD
        payment_method_types:
          type: array
          nullable: true
          description: >-
            Restricts the checkout to specific payment methods. Values are exact
            payment-method corridors, not payment types: `USD_CARD` and
            `NGN_CARD` are separate corridors, as is each of the nine mobile
            money corridors. Valid values: `USD_CARD` (international card: USD,
            GBP, EUR, CAD, AUD), `NGN_CARD` (Nigerian card, NGN),
            `NGN_BANK_TRANSFER` (Nigerian bank transfer, NGN), `NGN_OPAY` (Pay
            with OPay, NGN), `MOMO_GHS` (Ghana mobile money), `MOMO_KES` (Kenya
            mobile money), `MOMO_TZS` (Tanzania mobile money), `MOMO_UGX`
            (Uganda mobile money), `MOMO_XAF` (Central Africa CFA mobile money),
            `MOMO_XOF` (West Africa CFA mobile money), `MOMO_RWF` (Rwanda mobile
            money), `MOMO_MWK` (Malawi mobile money), `MOMO_ZMW` (Zambia mobile
            money), and `CRYPTO` (all supported crypto assets). A corridor you
            leave out is not offered. Restricting only narrows what the customer
            sees: it never adds a corridor your account is not already enabled
            for. If the restriction leaves no payable method, the request is
            rejected.
          items:
            type: string
          example:
            - USD_CARD
            - NGN_BANK_TRANSFER
        cancel_url:
          type: string
          format: uri
          nullable: true
          description: >-
            Where to send the customer if they cancel or abandon the checkout.
            Returned on the checkout so the hosted page can route back to it.
          example: https://shop.example.com/cart
        return_url:
          type: string
          format: uri
          nullable: true
          description: >-
            Deprecated alias for `success_url`, kept for backward compatibility.
            If both are set, `success_url` wins.
          example: https://shop.example.com/thanks
          deprecated: true
        success_url:
          type: string
          description: >-
            Where to redirect the customer after a successful payment. Bachs
            appends `?checkout_id=<id>`. This is the primary success-redirect
            field.
          example: https://shop.example.com/success
        customer:
          nullable: true
          oneOf:
            - $ref: '#/components/schemas/ExistingCustomerRequest'
            - $ref: '#/components/schemas/NewCustomerRequest'
          description: >-
            Customer for the checkout. Optional for a standard one-time hosted
            checkout, which can collect buyer details as customer_details.
            Required for recurring checkout. Supply customer_id for an existing
            customer, or email for a new customer; name is optional. Send
            customer_creation: always to create a customer record from details
            collected on the hosted page.
        metadata:
          type: object
          nullable: true
          description: Optional metadata (max 20 keys, max 10KB total).
          additionalProperties: true
        product_cart:
          type: array
          minItems: 1
          maxItems: 20
          items:
            $ref: '#/components/schemas/ProductItemRequest'
          description: >-
            Catalog products to include in this checkout session. Mutually
            exclusive with `pricing`.
        pricing:
          $ref: '#/components/schemas/MerchantIntent'
          nullable: true
          description: >-
            Raw pricing for a product-less (pure) checkout. Mutually exclusive
            with `product_cart`.
        platform_fee:
          type: string
          nullable: true
          description: >-
            The platform's cut of this sale, in the base currency of the sale,
            taken from the merchant's proceeds rather than from Bachs's
            processing fee. On a destination charge, this is one of two ways to
            state the split: the account receives the gross minus this amount.
            Mutually exclusive with `transfer_data.amount`. A destination charge
            needs one of the two; a direct charge can set this alone to move
            part of its own charge up to the platform. See [Platform
            fees](/connect/platform-fees).
          example: '20000.00'
        transfer_data:
          $ref: '#/components/schemas/TransferDataInput'
          nullable: true
          description: >-
            Names the account this checkout pays out to. Its presence, on its
            own, is what makes this a destination charge belonging to your
            platform rather than the account. A destination charge needs a split
            term: either `platform_fee` on the request root, or
            `transfer_data.amount` here. Omit `transfer_data` entirely, and act
            as the account with `X-Account-Id` instead, for a direct charge. See
            [Destination charges](/connect/split-payments/destination).
        reference:
          type: string
          maxLength: 128
          nullable: true
          description: >-
            Your own reference for this session, unique per account. Omit it and
            the session has none; use the session's `id` to track it.
          example: order_9876
        expires_in_minutes:
          type: integer
          minimum: 1
          maximum: 1440
          default: 60
          description: >-
            Minutes until the checkout session expires. Defaults to 60. After
            expiry the checkout URL is invalid.
          example: 60
        customer_creation:
          type: string
          enum:
            - always
            - if_required
          default: if_required
          description: >-
            Whether a buyer who identifies themselves on the hosted page also
            becomes a customer record. Applies only when you omit `customer`.
            `if_required` (default) keeps them out of your directory: `customer`
            stays `null`, no `customer.created` or `customer.updated` webhook
            fires, and their email and name reach you on `customer_details`
            instead. Their purchases still group together in your dashboard.
            `always` adds them to your directory, matched by email to a customer
            you already hold where one exists, and returns it on `customer`.
            That match is on the email alone, and an email typed on the checkout
            page is not verified, so a buyer who knows one of your customers'
            addresses has their purchase recorded against that customer. Ignored
            for a subscription or `setup` checkout, which always create a
            customer. See [Whether a guest becomes a
            customer](/guides/checkout/checkout-sessions#whether-a-guest-becomes-a-customer-customer-creation).
          example: if_required
        save_payment_method:
          type: boolean
          default: false
          description: >-
            Save the customer's card so you can charge it later without them
            present. Send it with a price and the customer pays now and the card
            is kept. Send it with no pricing and the checkout collects a card
            and charges nothing, which needs an existing customer
            (`customer.customer_id`) for the card to belong to. Only cards can
            be charged again, so a checkout that offers none is refused with
            `CHECKOUT_CANNOT_SAVE_PAYMENT_METHOD`.
    CreateCheckoutSessionResponse:
      type: object
      description: Response containing checkout session details and hosted checkout URL.
      properties:
        checkout_id:
          type: string
          description: Checkout identifier. Treat it as an opaque string.
          example: chk_1M2N3o4P5q6R7s8T
        checkout_url:
          type: string
          format: uri
          description: Hosted checkout URL where your customer can complete payment.
          example: https://checkout.bachs.io/c/Mz9wDp3sVn7QaTf
        status:
          type: string
          enum:
            - open
            - completed
            - expired
            - cancelled
          description: >-
            Current checkout status. `open`: awaiting customer payment, where
            every new session starts. `completed`: payment succeeded, a terminal
            state. `expired`: the session window elapsed before payment, a
            terminal state. `cancelled`: cancelled before completion, a terminal
            state.
          example: open
        expires_at:
          type: string
          format: date-time
          description: >-
            ISO 8601 timestamp indicating when the checkout will expire. After
            this time, customers cannot complete payment through this checkout.
          example: '2026-01-24T15:30:00.000Z'
        created_at:
          type: string
          format: date-time
          description: ISO 8601 timestamp indicating when the checkout was created.
          example: '2026-01-24T14:30:00.000Z'
        reference:
          type: string
          nullable: true
          description: >-
            Your own reference for this checkout, echoed back unchanged. `null`
            when you did not supply one.
          example: order_9876
        platform_fee:
          type: string
          nullable: true
          description: >-
            The platform's cut of this sale, echoed back from the request, in
            the base currency of the sale. The key is always present; it reads
            `null`, not `"0.00"`, on a checkout that carries no fee, and on a
            checkout that split the sale with `transfer_data.amount` instead.
            See [Platform fees](/connect/platform-fees).
          example: '20000.00'
        destination_amount:
          type: string
          nullable: true
          description: >-
            The seller's contracted share of this sale, echoed back from
            `transfer_data.amount`, in the base currency of the sale. Null on a
            checkout that carries no split, and on one that split the sale with
            `platform_fee` instead.
          example: '80000.00'
    ExistingCustomerRequest:
      type: object
      required:
        - customer_id
      properties:
        customer_id:
          type: string
          description: Existing customer ID.
          example: cust_1a2b3c4d5e6f
    NewCustomerRequest:
      type: object
      required:
        - email
      properties:
        email:
          type: string
          format: email
          description: Customer email address.
          example: jane@example.com
        name:
          type: string
          description: Optional customer name. If supplied, it must not be blank.
          example: Jane Doe
          nullable: true
        phone_number:
          type: string
          nullable: true
          description: Customer phone number.
          example: '+2348012345678'
    ProductItemRequest:
      type: object
      required:
        - product_id
      properties:
        product_id:
          type: string
          description: Product ID to include in checkout.
          example: prod_abc123
        quantity:
          type: integer
          minimum: 1
          default: 1
          description: Number of units for the product item.
          example: 1
        amount:
          type: string
          nullable: true
          description: >-
            Chosen amount for a pay-what-you-want price. For a catalog CUSTOM
            product, or an ad-hoc CUSTOM price (pre-filling the buyer's amount).
          example: '29.00'
        pricing:
          $ref: '#/components/schemas/AdhocPriceInput'
          nullable: true
    MerchantIntent:
      type: object
      required:
        - currency
      properties:
        currency:
          type: string
          description: >-
            Base currency code (e.g., 'USD', 'NGN'). Must be a supported fiat
            currency.
          example: USD
        amount:
          type: string
          description: >-
            Base amount as decimal string. Required for a fixed price; omit for
            a custom (buyer-entered) or free price. Minimum 100 for `NGN`, 1 for
            `USD` (and per-currency minimums for other supported currencies).
          example: '50.00'
        price_type:
          type: string
          enum:
            - fixed
            - custom
            - free
          description: >-
            `fixed` (default when amount is set) | `custom` (buyer enters the
            amount at checkout, within optional bounds, via the checkout-level
            set-amount) | `free` ($0).
        preset_amount:
          type: string
          description: Suggested starting amount for a custom price.
          example: '10.00'
        minimum_amount:
          type: string
          description: Lower bound for a custom price.
          example: '5.00'
        maximum_amount:
          type: string
          description: Upper bound for a custom price.
          example: '100.00'
        currency_options:
          type: object
          description: >-
            Currency-specific pricing overrides. Keys are fiat currency codes,
            values are decimal amount strings.
          additionalProperties:
            type: string
          example:
            NGN: '75000.00'
            GHS: '620.00'
    TransferDataInput:
      type: object
      required:
        - destination
      properties:
        destination:
          type: string
          description: >-
            The account to transfer the sale to. Its presence, on its own, is
            what makes this a destination charge. It must be one of your own
            accounts; any other ID returns `404` so the response never confirms
            that an unrelated account exists.
          example: acct_3Wq8ZfT1yHnJ5sVe
        amount:
          type: string
          nullable: true
          description: >-
            What the destination account receives, in the base currency of the
            sale. Supply this instead of `platform_fee` to fix the seller's
            share and let the platform absorb any variance in the total.
            Mutually exclusive with `platform_fee`; a request setting both is
            rejected with `400`.
          example: '80000.00'
    Error:
      type: object
      description: Standard error response format used across all API endpoints
      properties:
        detail:
          type: string
          description: Human-readable error message explaining what went wrong.
          example: Invalid request parameters
        error_code:
          type: string
          description: >-
            Machine-readable error code. Use this to handle errors
            programmatically. Common codes: VALIDATION_ERROR, UNAUTHORIZED,
            FORBIDDEN, NOT_FOUND, CONFLICT, TOO_MANY_REQUESTS,
            INTERNAL_SERVER_ERROR, BAD_GATEWAY, SERVICE_UNAVAILABLE.
          example: VALIDATION_ERROR
        errors:
          type: array
          description: >-
            Optional field-level details on some validation errors. Other
            validation responses contain only detail and error_code. Entry
            fields depend on the validation source.
          items:
            type: object
            properties:
              field:
                type: string
                description: The field that failed validation.
                example: amount
              message:
                type: string
                description: Description of the validation failure.
                example: Amount must be a positive decimal string
              type:
                type: string
                description: Error type identifier.
                example: value_error
              code:
                type: string
                description: >-
                  Optional requirement-field rejection code. Some validation
                  entries provide code instead of type.
                example: currency_not_supported
            required:
              - field
              - message
        doc_url:
          type: string
          description: Optional link to documentation for this error; some errors omit it.
          example: https://docs.bachs.io/api-reference/error-reference#general
      required:
        - detail
        - error_code
    AdhocPriceInput:
      type: object
      description: >-
        Ad-hoc price override for this checkout only (no product is created).
        Priced in the product's primary currency. Supports the same price types
        as catalog prices: `fixed`, `custom`, `free`.
      properties:
        price_type:
          type: string
          enum:
            - fixed
            - custom
            - free
          default: fixed
          description: >-
            `fixed` sets a set amount via `amount`. `custom` is
            pay-what-you-want, bounded by `minimum_amount`/`maximum_amount` with
            an optional `preset_amount`; the buyer picks the amount at checkout.
            `free` is a $0 line that completes without payment; on a recurring
            product it creates a free subscription (no card, renews with no
            charge).
        amount:
          type: string
          nullable: true
          description: >-
            The price, for a `fixed` ad-hoc price. Required for `fixed`; not
            valid for `custom`.
          example: '19.00'
        preset_amount:
          type: string
          nullable: true
          description: Suggested starting amount for a `custom` ad-hoc price.
          example: '10.00'
        minimum_amount:
          type: string
          nullable: true
          description: Lower bound for a `custom` ad-hoc price.
          example: '5.00'
        maximum_amount:
          type: string
          nullable: true
          description: Upper bound for a `custom` ad-hoc price.
          example: '100.00'
  responses:
    BadRequest:
      description: >-
        Bad Request - Validation errors or invalid request format. Check the
        `details` object for field-specific validation errors. Common causes:
        missing required fields, invalid data types, values outside allowed
        ranges, or invalid formats.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Invalid request parameters
            error_code: VALIDATION_ERROR
            errors:
              - field: amount
                message: Amount must be a positive decimal string
                type: value_error
      headers:
        X-RateLimit-Limit:
          description: Maximum number of requests allowed per minute
          schema:
            type: integer
            example: 100
        X-RateLimit-Remaining:
          description: Number of requests remaining in the current window
          schema:
            type: integer
            example: 95
        X-RateLimit-Reset:
          description: Unix timestamp when the rate limit window resets
          schema:
            type: integer
            example: 1706102400
    Unauthorized:
      description: >-
        Unauthorized - Invalid, missing, or expired API key. Verify your API key
        is correctly formatted and included in the Authorization header as
        `Bearer sk_sandbox_...` or `Bearer sk_live_...`. Check that your key
        hasn't been revoked.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Invalid API key
            error_code: UNAUTHORIZED
      headers:
        X-RateLimit-Limit:
          description: Maximum number of requests allowed per minute
          schema:
            type: integer
            example: 100
        X-RateLimit-Remaining:
          description: Number of requests remaining in the current window
          schema:
            type: integer
            example: 95
        X-RateLimit-Reset:
          description: Unix timestamp when the rate limit window resets
          schema:
            type: integer
            example: 1706102400
    Forbidden:
      description: >-
        Forbidden - API key does not have permission for the requested resource.
        Verify you're using the correct account's API key and that you're not
        trying to access another account's data.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: API key does not have permission for this operation
            error_code: FORBIDDEN
      headers:
        X-RateLimit-Limit:
          description: Maximum number of requests allowed per minute
          schema:
            type: integer
            example: 100
        X-RateLimit-Remaining:
          description: Number of requests remaining in the current window
          schema:
            type: integer
            example: 95
        X-RateLimit-Reset:
          description: Unix timestamp when the rate limit window resets
          schema:
            type: integer
            example: 1706102400
    NotFound:
      description: >-
        Not Found - The requested resource does not exist. Verify the resource
        ID is correct and that it belongs to your account.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Resource not found
            error_code: NOT_FOUND
      headers:
        X-RateLimit-Limit:
          description: Maximum number of requests allowed per minute
          schema:
            type: integer
            example: 100
        X-RateLimit-Remaining:
          description: Number of requests remaining in the current window
          schema:
            type: integer
            example: 95
        X-RateLimit-Reset:
          description: Unix timestamp when the rate limit window resets
          schema:
            type: integer
            example: 1706102400
    TooManyRequests:
      description: >-
        Too Many Requests - Rate limit exceeded. Standard tier allows 100
        requests per minute per API key. Wait a few seconds before retrying.
        Check X-RateLimit-Reset header for when the window resets.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Rate limit exceeded. Please retry after a few seconds.
            error_code: TOO_MANY_REQUESTS
      headers:
        X-RateLimit-Limit:
          description: Maximum number of requests allowed per minute
          schema:
            type: integer
            example: 100
        X-RateLimit-Remaining:
          description: Number of requests remaining in the current window (will be 0)
          schema:
            type: integer
            example: 0
        X-RateLimit-Reset:
          description: Unix timestamp when the rate limit window resets
          schema:
            type: integer
            example: 1706102400
        Retry-After:
          description: Number of seconds to wait before retrying
          schema:
            type: integer
            example: 30
    InternalServerError:
      description: >-
        Internal Server Error - An unexpected error occurred while processing
        the request. Retry with exponential backoff. If the issue persists,
        contact support with your request context.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: An unexpected error occurred. Please try again later.
            error_code: INTERNAL_SERVER_ERROR
      headers:
        X-RateLimit-Limit:
          description: Maximum number of requests allowed per minute
          schema:
            type: integer
            example: 100
        X-RateLimit-Remaining:
          description: Number of requests remaining in the current window
          schema:
            type: integer
            example: 95
        X-RateLimit-Reset:
          description: Unix timestamp when the rate limit window resets
          schema:
            type: integer
            example: 1706102400
  securitySchemes:
    ApiKeyAuth:
      type: http
      scheme: bearer
      bearerFormat: API Key
      description: >-
        Bearer token authentication. Pass your API key as `Authorization: Bearer
        sk_...`. See [Authentication](/authentication) for keys, scopes, and
        sandbox vs production.

````

This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.