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

# Create a refund

> Create a refund for a completed payment. Only one refund can be created per charge.



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/refunds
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
  /v1/refunds:
    post:
      tags:
        - Refunds
      summary: Create a refund
      description: >-
        Create a refund for a completed payment. Only one refund can be created
        per charge.
      operationId: createRefund
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateRefundRequest'
            example:
              charge_id: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
              reference: RF-20260713-0042
              amount: '29.00'
              fee_bearer: org
              reason: Customer requested cancellation
              idempotency_key: RF-20260713-0042
      responses:
        '201':
          description: Success - Refund created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RefundResponse'
              example:
                refund_id: b7f2c41a-9d38-4e6b-8c15-2a7d0e934f61
                charge_id: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
                reference: RF-20260713-0042
                status: processing
                requested_amount: '29.00'
                refunded_amount: null
                refund_fee_amount: '0.00'
                fee_bearer: org
                reason: Customer requested cancellation
                created_at: '2026-07-13T14:20:00.000Z'
                updated_at: '2026-07-13T14:20:00.000Z'
                completed_at: null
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
        - ApiKeyAuth: []
components:
  schemas:
    CreateRefundRequest:
      type: object
      required:
        - charge_id
        - reference
      properties:
        charge_id:
          type: string
          description: The ID of the payment to refund.
          example: ch_1a2b3c4d5e6f
        reference:
          type: string
          maxLength: 128
          description: >-
            Your unique identifier for this refund. Must be unique per account
            and environment.
          example: refund_9876
        refund_address:
          type: string
          nullable: true
          maxLength: 255
          description: >-
            Destination wallet address for crypto refunds. Required when the
            charge currency is a cryptocurrency.
          example: '0xabc123def456'
        amount:
          type: string
          nullable: true
          description: >-
            Optional partial refund amount in the charge settlement currency.
            Omit to refund the full remaining refundable balance. A crypto
            refund always returns the whole payment, so omit `amount`. On a
            payment that takes several refunds, omitting it refunds what is
            left.
          example: '10.00'
        fee_bearer:
          type: string
          nullable: true
          enum:
            - org
            - customer
          description: >-
            Who absorbs the refund fee. Only a crypto refund carries a fee.
            `org`: the fee is charged to your balance on top of the amount
            returned. `customer`: the fee is taken out of what the customer
            receives. Defaults to the fee handling set on your account. Case is
            ignored.
          example: org
        reason:
          type: string
          nullable: true
          maxLength: 500
          description: Human-readable reason for the refund.
          example: Customer requested cancellation
        idempotency_key:
          type: string
          nullable: true
          maxLength: 255
          description: >-
            A key you supply to make this request idempotent. If you send the
            same idempotency_key twice for the same charge, the second request
            returns the existing refund.
          example: idem_9f8e7d6c5b
        simulated_outcome:
          type: string
          nullable: true
          enum:
            - success
            - failed
          description: >-
            Test mode only. Force a specific refund outcome. Omit to use the
            default sandbox outcome.
          example: success
    RefundResponse:
      type: object
      properties:
        refund_id:
          type: string
          description: Pass this to retrieve the refund later.
          example: rfnd_4bK9c2Ea7d1Q5xZp
        charge_id:
          type: string
          description: >-
            The charge whose funds are being returned. A USD card payment can
            carry several refunds. Most other payments carry one refund that did
            not fail.
          example: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
        reference:
          type: string
          description: >-
            The reference you supplied on creation. Null for a refund made
            outside Bachs.
          example: refund_9876
          nullable: true
        status:
          type: string
          enum:
            - processing
            - success
            - failed
          description: >-
            Where the refund has reached. `processing`: the return has been
            accepted and your balance is already reserved, but the outcome is
            not yet known. `success`: the route that collected the payment has
            sent the money back to the customer. This is final. The customer's
            bank then takes its own time to show it. `failed`: the return did
            not go through and the reserved balance has been released. This is
            final for this refund, but it moved no money, so you can create a
            new refund for the payment.
          example: processing
        requested_amount:
          type: string
          description: >-
            The refund amount you requested, in the charge's settlement
            currency.
          example: '29.00'
        refunded_amount:
          type: string
          nullable: true
          description: >-
            The amount actually returned to the customer. Null until the refund
            completes or partially settles.
          example: null
        refund_fee_amount:
          type: string
          description: >-
            Only a crypto refund carries one: the network fee for sending the
            crypto back, in the charge's settlement currency. "0" for every
            other refund.
          example: '0.00'
        currency:
          type: string
          nullable: true
          description: >-
            The payment's settlement currency. All amounts on the refund are in
            it.
          example: USD
        fee_bearer:
          type: string
          enum:
            - org
            - customer
          description: >-
            Who absorbs the refund fee. `org`: the fee is charged to your
            balance on top of the amount returned. `customer`: the fee is taken
            out of what the customer receives.
          example: org
        reason:
          type: string
          nullable: true
          description: The reason you provided, or null if none was given.
          example: Customer requested cancellation
        created_at:
          type: string
          format: date-time
          description: ISO 8601 timestamp when the refund was created.
          example: '2026-04-27T12:00:00Z'
        updated_at:
          type: string
          format: date-time
          description: ISO 8601 timestamp of the last status update.
          example: '2026-04-27T12:00:00Z'
        completed_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            ISO 8601 timestamp when the refund reached a terminal status
            (`success` or `failed`). Null while still processing.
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