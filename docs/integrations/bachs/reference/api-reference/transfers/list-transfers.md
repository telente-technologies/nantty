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

# List transfers

> Returns transfers your platform was a party to, newest first.



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/transfers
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
  /v1/transfers:
    get:
      tags:
        - Transfers
      summary: List transfers
      description: Returns transfers your platform was a party to, newest first.
      operationId: listTransfers
      parameters:
        - name: limit
          in: query
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 50
          description: Number of transfers to return per page.
        - name: offset
          in: query
          required: false
          schema:
            type: integer
            minimum: 0
            default: 0
          description: Number of transfers to skip before the page starts.
        - name: connected_account_id
          in: query
          required: false
          schema:
            type: string
          description: Return only transfers involving this account, in either direction.
          example: acct_3Wq8ZfT1yHnJ5sVe
        - name: kind
          in: query
          required: false
          schema:
            type: string
            enum:
              - payout
              - manual
          description: >-
            Filter to one class of movement: `payout` or `manual`.
            `platform_fee` is no longer accepted here, see [Platform
            fees](/connect/platform-fees).
          example: payout
      responses:
        '200':
          description: >-
            A page of transfers. Each entry in `items` is a
            [Transfer](/api-reference/transfers/get-transfer).
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TransferListResponse'
              example:
                items:
                  - id: tr_8c1e04a7b93f2d6540ab
                    source: acct_7KpQ2mNv4XbR9dLc
                    destination: acct_3Wq8ZfT1yHnJ5sVe
                    amount: '7000.00'
                    currency: NGN
                    status: paid
                    description: 'Order #4471 seller share'
                    metadata: {}
                    transfer_group: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
                    kind: payout
                    source_charge_id: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
                    created_at: '2026-08-07T11:04:22.518Z'
                total: 128
                limit: 50
                offset: 0
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
      security:
        - ApiKeyAuth:
            - transfers:read
components:
  schemas:
    TransferListResponse:
      type: object
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/TransferResponse'
          description: The transfers on this page, newest first.
        pagination:
          $ref: '#/components/schemas/PaginationResponse'
    TransferResponse:
      type: object
      properties:
        id:
          type: string
          description: Unique identifier for this transfer.
          example: tr_8c1e04a7b93f2d6540ab
        source:
          type: string
          description: >-
            Whoever was debited. Your platform when sending a share to an
            account you own, the account when recovering one.
          example: acct_7KpQ2mNv4XbR9dLc
        destination:
          type: string
          description: Whoever was credited.
          example: acct_3Wq8ZfT1yHnJ5sVe
        amount:
          type: string
          description: The amount moved, as a decimal string in `currency`.
          example: '7000.00'
        currency:
          type: string
          description: Three-letter ISO 4217 currency code the transfer moved.
          example: NGN
        status:
          type: string
          enum:
            - pending
            - paid
          description: >-
            Whether the funds have moved. `paid`: the balances have been
            updated. `pending`: the transfer exists but its movement has not
            been recorded yet. Derived from the underlying movement, so it never
            disagrees with the balances.
          example: paid
        description:
          type: string
          nullable: true
          description: The description you supplied on creation.
          example: 'Order #4471 seller share'
        metadata:
          type: object
          additionalProperties: true
          description: The metadata you supplied on creation, returned unchanged.
        transfer_group:
          type: string
          nullable: true
          description: >-
            The group you supplied on creation, or `null` when the transfer was
            not tagged.
          example: ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f
        kind:
          type: string
          enum:
            - payout
            - manual
          description: >-
            What this movement is. `payout` is a seller's share of a sale you
            made, and `manual` is a transfer you created yourself. The
            platform's own cut of a sale is never a transfer; read it at
            [Platform fees](/connect/platform-fees).
          example: manual
        source_charge_id:
          type: string
          nullable: true
          description: >-
            The charge that funded this movement, when one did. Null on a
            transfer you created yourself, which is tied to nothing.
          example: null
        created_at:
          type: string
          description: When the transfer was created, ISO 8601 in UTC.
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