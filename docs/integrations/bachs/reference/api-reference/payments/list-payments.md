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

# List payments

> Return a paginated list of payments your account has received, newest first. Filter with query parameters for reconciliation and monitoring. List items carry a summary of each payment; call Retrieve a payment for the full object including fees, products, and status history.



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/payments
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
  /v1/payments:
    get:
      tags:
        - Payments
      summary: List payments
      description: >-
        Return a paginated list of payments your account has received, newest
        first. Filter with query parameters for reconciliation and monitoring.
        List items carry a summary of each payment; call Retrieve a payment for
        the full object including fees, products, and status history.
      operationId: listPayments
      parameters:
        - name: limit
          in: query
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 50
          description: Page size. Defaults to 50. Maximum is 100.
        - name: offset
          in: query
          schema:
            type: integer
            minimum: 0
            default: 0
          description: Number of records to skip before returning results.
        - name: status_filter
          in: query
          schema:
            type: string
            enum:
              - created
              - processing
              - succeeded
              - accepted
              - failed
              - expired
              - cancelled
              - refunded
              - partially_refunded
              - auto_refunded
              - underpaid
              - overpaid
          description: Optional exact status filter for charge records.
      responses:
        '200':
          description: Success - Payments list retrieved
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PaymentListResponse'
              example:
                items:
                  - id: chrg_1a2b3c4d5e
                    reference: order_9876
                    status: succeeded
                    is_refundable: true
                    amount: '10.00'
                    customer_name: Jane Doe
                    customer_email: customer@example.com
                    amount_paid: '10.00'
                    amount_remaining: '0.00'
                    settlement_amount: '10.00'
                    fee: '0.90'
                    vat: null
                    currency: USD
                    settlement_currency: USD
                    meta: null
                    transaction_date: '2026-04-27T12:00:00Z'
                    completed_at: '2026-04-27T12:00:05Z'
                pagination:
                  next_cursor: null
                  prev_cursor: null
                  has_more: false
                  limit: 50
                  offset: 0
                  returned: 1
                  total: 1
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
    PaymentListResponse:
      type: object
      description: A paginated list of payments.
      properties:
        items:
          type: array
          description: Payments for the current page.
          items:
            $ref: '#/components/schemas/PaymentListItemResponse'
        pagination:
          $ref: '#/components/schemas/PaymentPagination'
      required:
        - items
        - pagination
    PaymentListItemResponse:
      type: object
      description: Paginated list representation of a payment record.
      properties:
        reference:
          type: string
          nullable: true
          description: Checkout reference for this payment when available.
          example: order_9876
        id:
          type: string
          nullable: true
          description: payment ID for retrieval and reconciliation.
          example: chrg_1a2b3c4d5e
        status:
          type: string
          description: Current payment status for this payment.
          example: succeeded
        failure_message:
          type: string
          nullable: true
          description: >-
            Why the payment failed, in words you can show your customer. Null
            unless `status` is `failed`.
          example: The payment was declined. Try again or use another payment method.
        is_refundable:
          type: boolean
          nullable: true
          description: Whether this payment is currently eligible for refund operations.
          example: true
        amount:
          type: string
          description: Requested payment amount in `currency`.
          example: '10.00'
        customer_name:
          type: string
          description: >-
            Customer full name from checkout data. May be empty when
            unavailable.
          example: Jane Doe
        customer_email:
          type: string
          description: Customer email from checkout data. May be empty when unavailable.
          example: customer@example.com
        amount_paid:
          type: string
          nullable: true
          description: Amount received so far for this payment.
          example: '10.00'
        amount_remaining:
          type: string
          nullable: true
          description: Remaining amount expected before full completion.
          example: '0.00'
        settlement_amount:
          type: string
          nullable: true
          description: Settlement-side amount captured for this payment.
          example: '10.00'
        settlement_currency:
          type: string
          nullable: true
          description: Settlement currency code for `settlement_amount`.
          example: USD
        fee:
          type: string
          nullable: true
          description: >-
            The Bachs processing fee on this payment, as a decimal string in the
            item's `currency`. The same figure the retrieve endpoint returns as
            `fees.amount`, without the currency beside it. `null` on a payment
            that carries no processing fee. See [Fees](/for-you/fees).
          example: '0.90'
        vat:
          type: string
          nullable: true
          description: Reserved VAT field in list responses. May be null.
          example: null
        currency:
          type: string
          description: Payment currency code.
          example: USD
        meta:
          type: object
          nullable: true
          additionalProperties: true
          description: Public metadata attached to the payment when available.
          example: null
        transaction_date:
          type: string
          format: date-time
          nullable: true
          description: ISO 8601 timestamp when the payment was created.
          example: '2026-04-27T12:00:00Z'
        completed_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            ISO 8601 timestamp when the payment reached a successful terminal
            state.
          example: '2026-04-27T12:00:05Z'
        platform_fee:
          type: string
          nullable: true
          description: >-
            On a destination charge stated fee-first, the platform's cut of this
            sale, as a decimal string in `currency`. Null on every other
            payment, including one whose split was stated share-first.
          example: '20.00'
        destination_amount:
          type: string
          nullable: true
          description: >-
            On a destination charge stated share-first, the amount the connected
            account receives, as a decimal string. Null on every other payment,
            including one whose split was stated fee-first.
          example: '80.00'
        payment_method:
          type: object
          nullable: true
          description: How the payment was made. `null` when not recorded.
          properties:
            type:
              type: string
              description: >-
                The payment rail, lowercased. A virtual account deposit or a
                checkout bank transfer in naira is `ngn_bank_transfer`.
              example: ngn_bank_transfer
            brand:
              type: string
              nullable: true
              description: Card brand. Card payments only.
            last4:
              type: string
              nullable: true
              description: Last four card digits. Card payments only.
        source:
          type: object
          nullable: true
          description: >-
            Where the payment came from. `null` when there is no channel,
            checkout or reference, as on a virtual account deposit.
          properties:
            type:
              type: string
              nullable: true
              description: The channel the payment came through.
            checkout_id:
              type: string
              nullable: true
              description: >-
                The checkout that created the payment. Absent or `null` for a
                virtual account deposit.
            reference:
              type: string
              nullable: true
              description: Your checkout reference, when one was supplied.
        description:
          type: string
          nullable: true
          description: >-
            The payment narration, when there is one. For a bank transfer this
            is the sender's description, which is often blank.
        fee_paid_by:
          type: string
          nullable: true
          enum:
            - merchant
            - platform
          description: >-
            Who Bachs's processing fee came from on this charge. `merchant`
            means it came out of the charge itself. `platform` means the
            platform's own balance covered it. Null until the charge settles,
            because the outcome is not decided before then.
          example: merchant
      required:
        - status
        - amount
        - customer_name
        - customer_email
        - currency
    PaymentPagination:
      type: object
      description: Pagination details for a payments list.
      properties:
        next_cursor:
          type: string
          nullable: true
          description: Cursor for the next page, or `null` on the last page.
          example: cur_50
        prev_cursor:
          type: string
          nullable: true
          description: Cursor for the previous page, or `null` on the first page.
          example: null
        has_more:
          type: boolean
          description: Whether more results exist after this page.
          example: true
        limit:
          type: integer
          description: The page size that was applied.
          example: 50
        offset:
          type: integer
          description: The offset that was applied.
          example: 0
        returned:
          type: integer
          description: Number of items returned on this page.
          example: 50
        total:
          type: integer
          description: Total number of payments matching the query.
          example: 150
      required:
        - has_more
        - limit
        - offset
        - returned
        - total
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