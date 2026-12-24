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

# List platform fees

> Returns platform fees your organization was a party to, newest first. Both the account a fee was collected from and the platform that earned it can list it.



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/platform_fees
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
  /v1/platform_fees:
    get:
      tags:
        - Platform Fees
      summary: List platform fees
      description: >-
        Returns platform fees your organization was a party to, newest first.
        Both the account a fee was collected from and the platform that earned
        it can list it.
      operationId: listPlatformFees
      parameters:
        - name: limit
          in: query
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 50
          description: Number of platform fees to return per page.
        - name: offset
          in: query
          required: false
          schema:
            type: integer
            minimum: 0
            default: 0
          description: Number of platform fees to skip before the page starts.
        - name: charge
          in: query
          required: false
          schema:
            type: string
          description: Filter to the platform fee struck against this charge.
          example: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
      responses:
        '200':
          description: >-
            A page of platform fees. Each entry in `items` is a [Platform
            fee](/api-reference/platform-fees/get-platform-fee).
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PlatformFeeListResponse'
              example:
                items:
                  - id: pf_8c1e04a7b93f2d6540ab1234
                    charge: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
                    collected_from: acct_3Wq8ZfT1yHnJ5sVe
                    earned_by: acct_7KpQ2mNv4XbR9dLc
                    amount: '20000.00'
                    currency: NGN
                    amount_refunded: '0.00'
                    refunded: false
                    created_at: '2026-08-07T11:04:22.518Z'
                pagination:
                  next_cursor: null
                  prev_cursor: null
                  has_more: true
                  limit: 50
                  offset: 0
                  returned: 1
                  total: 42
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
      security:
        - ApiKeyAuth:
            - transfers:read
components:
  schemas:
    PlatformFeeListResponse:
      type: object
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/PlatformFeeResponse'
          description: The platform fees on this page, newest first.
        pagination:
          $ref: '#/components/schemas/PaginationResponse'
          description: Pagination cursors and counts. See the Pagination guide.
    PlatformFeeResponse:
      type: object
      properties:
        id:
          type: string
          description: The platform fee's unique identifier, prefixed `pf_`.
          example: pf_8c1e04a7b93f2d6540ab1234
        charge:
          type: string
          description: The charge that this fee was struck against, prefixed `ch_`.
          example: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
        collected_from:
          type: string
          description: >-
            The account the fee was collected from: the seller on a destination
            charge, or the merchant itself on a direct charge.
          example: acct_3Wq8ZfT1yHnJ5sVe
        earned_by:
          type: string
          description: The platform that earned the fee.
          example: acct_7KpQ2mNv4XbR9dLc
        amount:
          type: string
          description: The fee amount, as a decimal string in `currency`.
          example: '20000.00'
        currency:
          type: string
          description: >-
            The currency the sale was struck in, before any conversion, as an
            ISO 4217 code.
          example: NGN
        amount_refunded:
          type: string
          description: >-
            How much of this fee has been reversed. Currently always `"0.00"`: a
            platform fee is not reversed when its charge is refunded.
          example: '0.00'
        refunded:
          type: boolean
          description: >-
            Whether the fee has been fully reversed. Derived from
            `amount_refunded` against `amount`, so it cannot disagree with them.
          example: false
        created_at:
          type: string
          description: When the fee was recorded, ISO 8601 in UTC.
          example: '2026-08-07T11:04:22.518Z'
    PaginationResponse:
      type: object
      properties:
        next_cursor:
          type: string
          nullable: true
        prev_cursor:
          type: string
          nullable: true
        has_more:
          type: boolean
        limit:
          type: integer
        offset:
          type: integer
        returned:
          type: integer
        total:
          type: integer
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