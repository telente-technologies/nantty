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

# Create Payout

> Send money to a payout destination you have registered. `amount` is what the destination receives, and the fee is charged on top, so the balance must cover `total_debited`. Paying out in a different currency from the balance you are debiting omits `amount` and passes `quote_id` instead. A payout to mobile money or to a bank outside Nigeria needs the account's name, email and address on file, or it is refused with `400 PAYOUT_RECIPIENT_INCOMPLETE`, whose `detail` names what is missing. A connected account also needs [international payouts](/connect/capabilities#international-payouts) on (`400 INTERNATIONAL_PAYOUTS_NOT_ENABLED`).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/payouts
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
  /v1/payouts:
    post:
      tags:
        - Payouts
      summary: Create Payout
      description: >-
        Send money to a payout destination you have registered. `amount` is what
        the destination receives, and the fee is charged on top, so the balance
        must cover `total_debited`. Paying out in a different currency from the
        balance you are debiting omits `amount` and passes `quote_id` instead. A
        payout to mobile money or to a bank outside Nigeria needs the account's
        name, email and address on file, or it is refused with `400
        PAYOUT_RECIPIENT_INCOMPLETE`, whose `detail` names what is missing. A
        connected account also needs [international
        payouts](/connect/capabilities#international-payouts) on (`400
        INTERNATIONAL_PAYOUTS_NOT_ENABLED`).
      operationId: createPayout
      parameters:
        - name: Idempotency-Key
          in: header
          required: false
          schema:
            type: string
          description: >-
            Recommended. If the same key is retried with an identical request
            body, the cached response is returned rather than sending a second
            payout. Retrying the same key with a different body returns `409
            IDEMPOTENCY_CONFLICT`.
        - name: X-Account-Id
          in: header
          required: false
          schema:
            type: string
          description: >-
            Pay out on behalf of an account you own rather than your own
            account. The destination, balance, and payout are all scoped to that
            party.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreatePayoutRequest'
            example:
              destination: pd_7Kq2mNv4XbR9dLc0
              amount: '5000.00'
              reference: payout-2026-08-07-001
              narration: Invoice 1042
      responses:
        '200':
          description: Success - Payout created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CreatePayoutResponse'
              example:
                id: pay_4Xr9dLc0mNv7Kq2B
                status: pending
                amount: '5000.00'
                currency: NGN
                source_currency: NGN
                fee: '100.00'
                total_debited: '5100.00'
                destination: pd_7Kq2mNv4XbR9dLc0
                reference: payout-2026-08-07-001
                narration: Invoice 1042
                session_id: null
                failure_reason: null
                created_at: '2026-08-07T14:30:00.000Z'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '404':
          $ref: '#/components/responses/NotFound'
        '409':
          $ref: '#/components/responses/Conflict'
        '429':
          $ref: '#/components/responses/TooManyRequests'
        '500':
          $ref: '#/components/responses/InternalServerError'
      security:
        - ApiKeyAuth:
            - payouts:write
components:
  schemas:
    CreatePayoutRequest:
      type: object
      description: >-
        Send money to a registered destination. Exactly one of `amount` or
        `quote_id` is required, never both and never neither. `amount` funds a
        same-currency payout; `quote_id` funds a cross-currency payout, since
        the quote already fixes both sides.
      required:
        - destination
      properties:
        destination:
          type: string
          description: >-
            The ID of a payout destination belonging to your account. The
            destination must be usable (`is_usable: true`).
          example: pd_7Kq2mNv4XbR9dLc0
        amount:
          type: string
          nullable: true
          description: >-
            The amount the destination should receive, as a decimal string (e.g.
            "5000.00"), in the destination's currency. The fee is charged on top
            of this amount, not deducted from it. Omit when supplying
            `quote_id`.
          example: '5000.00'
        quote_id:
          type: string
          nullable: true
          description: >-
            A quote ID from Create Payout Quote. Required for cross-currency
            payouts, where the source currency differs from the destination's
            currency. Omit `amount` when supplying this field.
          example: null
        reference:
          type: string
          maxLength: 128
          nullable: true
          description: >-
            Your own reference for this payout, up to 128 characters: letters,
            digits, `.`, `-` and `_`, with no spaces. It must be unique on your
            account. Sending one you have already used returns `400` with
            `Reference already exists for this organization`. Use it to find the
            payout later with List Payouts (`GET /v1/payouts?reference=...`).
            Omit it and the payout has none; use the payout's `id` to track it.
          example: payout-2026-08-07-001
        narration:
          type: string
          maxLength: 100
          nullable: true
          example: Invoice 1042
          description: >-
            A short note for the recipient's bank statement. Keep it under 15
            characters, with the part that matters first, such as an invoice
            number. We accept up to 100 characters, but many banks show only the
            first few, and some show their own label instead. Spaces at the
            start and end are removed, and an empty value counts as not sent.
            Line breaks and other control characters return `400` with
            `VALIDATION_ERROR`. When you send none, bank and mobile money
            payouts carry `Bachs Payout`.
        metadata:
          type: object
          nullable: true
          additionalProperties: true
          description: Arbitrary key-value data to attach to the payout.
          example: null
    CreatePayoutResponse:
      $ref: '#/components/schemas/PayoutResponse'
    PayoutResponse:
      type: object
      description: >-
        The one shape a payout has on this API, across create, retrieve and
        list. `amount` is denominated in `currency`; `fee` and `total_debited`
        are denominated in `source_currency`. The two differ on every
        cross-currency payout, so the debit side must say which one it is in.
        For a same-currency payout `source_currency` equals `currency`.
      required:
        - id
        - status
        - amount
        - currency
      properties:
        id:
          type: string
          description: The payout ID. Use this to look it up with Get Payout.
          example: pay_4Xr9dLc0mNv7Kq2B
        status:
          type: string
          enum:
            - pending
            - processing
            - completed
            - failed
          description: >-
            `pending`: accepted and queued. `processing`: submitted to the
            payment rail. `completed`: delivered to the destination. `failed`:
            could not be delivered, see `failure_reason`.
          example: pending
        amount:
          type: string
          description: The net amount delivered to the destination, in `currency`.
          example: '5000.00'
        currency:
          type: string
          description: >-
            The destination's currency. `amount` is denominated in this
            currency.
          example: NGN
        source_currency:
          type: string
          description: >-
            The currency of the balance being debited. `fee` and `total_debited`
            are denominated in this currency. Equal to `currency` for a
            same-currency payout; different for a cross-currency payout funded
            with a `quote_id`.
          example: NGN
          nullable: true
        fee:
          type: string
          description: The fee charged for this payout, in `source_currency`.
          example: '100.00'
          nullable: true
        total_debited:
          type: string
          description: >-
            The gross amount debited from your balance, in `source_currency`.
            Equals `amount` + `fee` only for a same-currency payout, because on
            a cross-currency payout `amount` is in a different currency, so the
            two do not add up.
          example: '5100.00'
          nullable: true
        destination:
          type: string
          description: The payout destination ID this payout was sent to.
          example: pd_7Kq2mNv4XbR9dLc0
          nullable: true
        reference:
          type: string
          nullable: true
          description: >-
            The reference you set when you created the payout. `null` if you set
            none.
          example: payout-2026-08-07-001
        narration:
          type: string
          nullable: true
          example: Invoice 1042
          description: >-
            The narration we sent with this payout: the `narration` you sent, or
            our default text when you sent none (`Bachs Payout` on bank and
            mobile money payouts). `null` on a crypto payout without one. The
            recipient's bank may show it shortened, or show its own label
            instead.
        session_id:
          type: string
          nullable: true
          example: null
          description: >-
            The NIP session ID of a payout to a Nigerian bank account: the ID
            the receiving bank uses to trace the transfer. Give it to the
            recipient or their bank when they ask where the money is. `null`
            until `status` is `completed`, and always `null` on other payout
            types. Payouts completed before 22 October 2026 have none.
        failure_reason:
          type: string
          nullable: true
          description: Populated only when `status` is `failed`.
          example: null
        created_at:
          type: string
          format: date-time
          nullable: true
          description: ISO 8601 creation timestamp.
          example: '2026-08-07T14:30:00.000Z'
        completed_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            ISO 8601 timestamp of when the payout reached a terminal state.
            `null` while `status` is `pending` or `processing`.
          example: null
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
    Conflict:
      description: >-
        Conflict - Duplicate request detected (idempotency). This occurs when
        the same request is made multiple times with the same idempotency key.
        The original request's response is returned.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Duplicate request detected
            error_code: CONFLICT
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