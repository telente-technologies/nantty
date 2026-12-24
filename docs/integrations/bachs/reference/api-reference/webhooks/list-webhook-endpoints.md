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

# List webhook endpoints

> List all webhook endpoints for your account. Requires the `webhooks:read` scope.



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/webhooks/endpoints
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
  /v1/webhooks/endpoints:
    get:
      tags:
        - Webhooks
      summary: List webhook endpoints
      description: >-
        List all webhook endpoints for your account. Requires the
        `webhooks:read` scope.
      operationId: listWebhookEndpoints
      parameters:
        - name: limit
          in: query
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 50
          description: Number of endpoints to return per page.
        - name: offset
          in: query
          required: false
          schema:
            type: integer
            minimum: 0
            default: 0
          description: Number of endpoints to skip before the page starts.
        - name: cursor
          in: query
          required: false
          schema:
            type: string
          description: >-
            Cursor from a previous page's `pagination.next_cursor`. Takes
            precedence over `offset` when both are sent.
      responses:
        '200':
          description: Your webhook endpoints.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/WebhookEndpointListResponse'
              example:
                items:
                  - endpoint_id: whe_a1e823c073ab743ce5969ceef2db4d42
                    name: Production events
                    url: https://api.example.com/webhooks/bachs
                    enabled: true
                    disabled_at: null
                    disabled_reason: null
                    event_types:
                      - checkout.completed
                      - collection.succeeded
                      - payout.paid
                      - refund.paid
                    event_source: account
                    created_at: '2026-03-09T10:00:00.000Z'
                    updated_at: '2026-03-09T10:00:00.000Z'
                  - endpoint_id: whe_e1eae19222ebc5e7e2b4270eaf6f4dec
                    name: Account monitor
                    url: https://api.example.com/webhooks/bachs/connected
                    enabled: false
                    disabled_at: '2026-03-12T14:05:00.000Z'
                    disabled_reason: consecutive_failures
                    event_types:
                      - account.updated
                      - capability.updated
                      - transfer.created
                    event_source: connect
                    created_at: '2026-02-14T08:30:00.000Z'
                    updated_at: '2026-03-12T14:05:00.000Z'
                pagination:
                  next_cursor: null
                  prev_cursor: null
                  has_more: false
                  limit: 50
                  offset: 0
                  returned: 2
                  total: 2
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '429':
          $ref: '#/components/responses/TooManyRequests'
      security: []
components:
  schemas:
    WebhookEndpointListResponse:
      type: object
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/WebhookEndpoint'
          description: >-
            The webhook endpoints registered on this account, newest first. One
            page of them, bounded by `limit`.
        pagination:
          allOf:
            - $ref: '#/components/schemas/PaginationResponse'
          description: >-
            Where this page sits in the full set, and the cursor for the next
            one. See [Pagination](/guides/pagination).
      required:
        - items
        - pagination
    WebhookEndpoint:
      type: object
      description: >-
        A webhook endpoint: a URL Bachs delivers events to, and the events it is
        subscribed to.
      properties:
        endpoint_id:
          type: string
          description: >-
            Use this identifier to fetch, update, delete, or rotate the secret
            on this endpoint, and to scope event listings to it.
          example: whe_a1e823c073ab743ce5969ceef2db4d42
        name:
          type: string
          description: >-
            The label you gave the endpoint. It is never sent to the endpoint
            itself.
          example: Production events
        url:
          type: string
          description: >-
            The HTTPS URL we POST each subscribed event to. It must be reachable
            from the public internet and return a 2xx within 10 seconds.
            Anything else is recorded as a failed attempt; see
            [Retries](/guides/webhooks/overview#retries) for which failures we
            try again.
          format: uri
          example: https://api.example.com/webhooks/bachs
        enabled:
          type: boolean
          description: >-
            When `true`, matching events are delivered here. When `false`,
            nothing is sent to this URL, not even retries that were already
            queued, and events from while it was off are not sent later. We set
            it to `false` ourselves when deliveries keep failing; see
            `disabled_reason` and [When an endpoint keeps
            failing](/guides/webhooks/overview#when-an-endpoint-keeps-failing).
          example: true
        disabled_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            When we turned this endpoint off because its deliveries kept
            failing, as an ISO 8601 timestamp in UTC. `null` while the endpoint
            is enabled, and when you turned it off yourself. See [When an
            endpoint keeps
            failing](/guides/webhooks/overview#when-an-endpoint-keeps-failing).
          example: '2026-03-12T14:05:00.000Z'
        disabled_reason:
          type: string
          enum:
            - consecutive_failures
            - null
          nullable: true
          description: >-
            Why we turned this endpoint off. `consecutive_failures`: every
            delivery to it failed for at least 72 hours, with no success in
            between, and we emailed a warning at least 48 hours earlier. `null`
            while the endpoint is enabled, and when you turned it off yourself.
          example: consecutive_failures
        event_types:
          type: array
          description: >-
            The event types this endpoint receives, stored lowercase. Anything
            not listed is never delivered here, so add a type before you rely on
            it.
          items:
            type: string
            enum:
              - account.updated
              - balance_alert.triggered
              - capability.updated
              - checkout.completed
              - checkout.expired
              - collection.failed
              - collection.succeeded
              - collection.underpaid
              - conversion.completed
              - conversion.failed
              - customer.created
              - customer.subscription.created
              - customer.subscription.deleted
              - customer.subscription.updated
              - customer.updated
              - dispute.alert.created
              - dispute.created
              - dispute.lost
              - dispute.updated
              - dispute.won
              - invoice.created
              - invoice.paid
              - invoice.payment_failed
              - payment_method.saved
              - payout.created
              - payout.failed
              - payout.paid
              - payout_destination.approved
              - payout_destination.rejected
              - refund.created
              - refund.failed
              - refund.paid
              - resolution_case.closed
              - resolution_case.created
              - resolution_case.updated
              - settlement.available
              - transfer.created
          example:
            - collection.succeeded
            - collection.failed
        created_at:
          type: string
          description: When the endpoint was created, as an ISO 8601 timestamp in UTC.
          example: '2026-03-09T10:00:00.000Z'
        updated_at:
          type: string
          description: >-
            When the endpoint was last changed, as an ISO 8601 timestamp in UTC.
            Rotating the signing secret updates this.
          example: '2026-03-09T10:00:00.000Z'
        event_source:
          type: string
          enum:
            - account
            - connect
            - all
          description: >-
            Which account's events reach this endpoint. `account`: only events
            that happened on your own account. `connect`: only events that
            happened on accounts you own. `all`: both.
          example: account
      required:
        - endpoint_id
        - name
        - url
        - enabled
        - event_types
        - created_at
        - updated_at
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