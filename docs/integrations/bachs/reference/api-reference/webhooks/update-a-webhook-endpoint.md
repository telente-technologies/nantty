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

# Update a webhook endpoint

> Update an endpoint's name, URL, or subscribed events, or turn it on or off. Only the fields you send are changed. Send `{"enabled": true}` to turn back on an endpoint we turned off after repeated failures; see [When an endpoint keeps failing](/guides/webhooks/overview#when-an-endpoint-keeps-failing). Requires the `webhooks:write` scope.



## OpenAPI

````yaml /docs/openapi/openapi.json patch /v1/webhooks/endpoints/{endpoint_id}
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
  /v1/webhooks/endpoints/{endpoint_id}:
    patch:
      tags:
        - Webhooks
      summary: Update a webhook endpoint
      description: >-
        Update an endpoint's name, URL, or subscribed events, or turn it on or
        off. Only the fields you send are changed. Send `{"enabled": true}` to
        turn back on an endpoint we turned off after repeated failures; see
        [When an endpoint keeps
        failing](/guides/webhooks/overview#when-an-endpoint-keeps-failing).
        Requires the `webhooks:write` scope.
      operationId: updateWebhookEndpoint
      parameters:
        - name: endpoint_id
          in: path
          required: true
          schema:
            type: string
          description: The webhook endpoint's ID.
          example: whe_1a2b3c4d5e
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UpdateWebhookEndpointRequest'
            example:
              name: Production events (v2 receiver)
              url: https://api.example.com/webhooks/bachs/v2
              event_types:
                - checkout.completed
                - collection.succeeded
                - collection.failed
                - payout.paid
                - refund.paid
              event_source: all
              enabled: true
      responses:
        '200':
          description: The updated endpoint.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/WebhookEndpoint'
              example:
                endpoint_id: whe_a1e823c073ab743ce5969ceef2db4d42
                name: Production events (v2 receiver)
                url: https://api.example.com/webhooks/bachs/v2
                enabled: true
                disabled_at: null
                disabled_reason: null
                event_types:
                  - checkout.completed
                  - collection.succeeded
                  - collection.failed
                  - payout.paid
                  - refund.paid
                event_source: all
                created_at: '2026-03-09T10:00:00.000Z'
                updated_at: '2026-03-11T09:22:04.000Z'
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '404':
          $ref: '#/components/responses/NotFound'
        '422':
          $ref: '#/components/responses/ValidationError'
        '429':
          $ref: '#/components/responses/TooManyRequests'
      security: []
components:
  schemas:
    UpdateWebhookEndpointRequest:
      type: object
      description: >-
        Fields to update on a webhook endpoint. Only the fields you send are
        changed.
      properties:
        name:
          type: string
          description: >-
            Replaces the endpoint's label. Omit it to leave the current label
            unchanged.
          example: Production events (v2 receiver)
          nullable: true
        url:
          type: string
          description: >-
            Moves delivery to a different HTTPS URL. Events already queued for
            the old URL are retried against the new one, so cut over only once
            the new receiver is live.
          format: uri
          example: https://api.example.com/webhooks/bachs/v2
          nullable: true
        event_types:
          type: array
          nullable: true
          description: >-
            Replaces the whole subscription list rather than adding to it, so
            send every type you still want. Omit the field to leave the current
            list untouched; sending an empty array is rejected.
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
        event_source:
          type: string
          enum:
            - account
            - connect
            - all
          description: >-
            Changes which account's events reach this endpoint. `account`: only
            your own account's events. `connect`: only the events of accounts
            you own. `all`: both. Omit it to leave the current setting
            unchanged.
          example: all
        enabled:
          type: boolean
          nullable: true
          description: >-
            Send `false` to stop all deliveries to this endpoint, or `true` to
            turn it back on. Turning it on clears its failure history,
            `disabled_at` and `disabled_reason`, but events from while it was
            off are not sent; [resend them](/guides/webhooks/replay-events) if
            you need them. Omit it to leave the endpoint as it is.
          example: true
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
    ValidationError:
      description: >-
        Validation Error - one or more fields failed validation. Inspect
        `errors[]` for the field, the message, and the failure type, correct
        them, and retry.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Validation failed for one or more fields
            error_code: VALIDATION_ERROR
            doc_url: https://docs.bachs.io/api-reference/error-reference#general
            errors:
              - field: name
                message: This field is required
                type: missing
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