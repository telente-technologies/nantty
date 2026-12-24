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

# List events for an endpoint

> List the events delivered (or attempted) to a specific endpoint. Requires the `webhooks:read` scope.



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/webhooks/endpoints/{endpoint_id}/events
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
  /v1/webhooks/endpoints/{endpoint_id}/events:
    get:
      tags:
        - Webhooks
      summary: List events for an endpoint
      description: >-
        List the events delivered (or attempted) to a specific endpoint.
        Requires the `webhooks:read` scope.
      operationId: listWebhookEndpointEvents
      parameters:
        - name: endpoint_id
          in: path
          required: true
          schema:
            type: string
          description: The webhook endpoint's ID.
          example: whe_1a2b3c4d5e
        - name: limit
          in: query
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 100
            default: 50
          description: Maximum results to return (1–100, default 50).
        - name: offset
          in: query
          required: false
          schema:
            type: integer
            minimum: 0
            default: 0
          description: Number of results to skip.
      responses:
        '200':
          description: Events for the endpoint.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/WebhookEndpointEventsListResponse'
              example:
                items:
                  - event_id: evt_5d50b401e3e47948235c374ae57b8807
                    event_type: customer.created
                    entity_id: cust_9ae63038729d2d6b793423bdbc27c19a
                    attempts: 2
                    success: 1
                    failed: 1
                    last_attempt_status: succeeded
                    last_attempt_http_status: 200
                    last_attempt_error: null
                    last_attempt_at: '2026-03-09T10:02:41.000Z'
                  - event_id: evt_2a960a1d977989742bbdceee5c7cc398
                    event_type: checkout.completed
                    entity_id: 9d7c1f0b-4a52-4f0e-9d3b-6b8e2c11a4f7
                    attempts: 1
                    success: 0
                    failed: 1
                    last_attempt_status: failed
                    last_attempt_http_status: null
                    last_attempt_error: Connection timed out after 10s
                    last_attempt_at: '2026-03-09T09:41:18.000Z'
                total: 2
                limit: 50
                offset: 0
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '404':
          $ref: '#/components/responses/NotFound'
        '429':
          $ref: '#/components/responses/TooManyRequests'
      security: []
components:
  schemas:
    WebhookEndpointEventsListResponse:
      type: object
      description: A paginated list of events delivered to an endpoint.
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/WebhookEndpointEventListItem'
          description: >-
            The events this endpoint has been sent, newest attempt first. Each
            entry summarises delivery to this one endpoint; fetch the full
            payload and every attempt with [Get Endpoint
            Event](/api-reference/webhooks/get-webhook-endpoint-event).
        total:
          type: integer
          description: >-
            How many distinct events this endpoint has delivery attempts for,
            ignoring `limit` and `offset`. Use it to decide whether another page
            is worth requesting.
          example: 2
        limit:
          type: integer
          description: >-
            The page size actually applied, which is clamped to between 1 and
            100 whatever you request.
          example: 50
        offset:
          type: integer
          description: >-
            How many events were skipped before this page. Add `limit` to it to
            request the next page.
          example: 0
      required:
        - items
        - total
        - limit
        - offset
    WebhookEndpointEventListItem:
      type: object
      description: A summary of an event's delivery to one endpoint.
      properties:
        event_id:
          type: string
          description: >-
            Pass this to [Get Endpoint
            Event](/api-reference/webhooks/get-webhook-endpoint-event) for the
            full payload and attempt history, or to the resend endpoint to try
            delivery again.
          example: evt_5d50b401e3e47948235c374ae57b8807
        event_type:
          type: string
          description: >-
            What happened, in `resource.action` form, for example
            `customer.created` or `payout.paid`. Branch on this before reading
            the payload.
          example: customer.created
        entity_id:
          type: string
          description: >-
            The identifier of the resource the event is about, so you can
            correlate the event with your own records without opening the
            payload. It is `null` when the event carries no identifiable
            resource.
          example: cust_9ae63038729d2d6b793423bdbc27c19a
          nullable: true
        attempts:
          type: integer
          description: >-
            How many times we have tried to deliver this event to this endpoint,
            including the original send and every retry.
          example: 2
        success:
          type: integer
          description: >-
            How many of those attempts your endpoint answered with a 2xx.
            Anything above zero means you have received this event at least once
            and should have handled it idempotently.
          example: 1
        failed:
          type: integer
          description: >-
            How many of those attempts were rejected or never connected. A
            non-zero value with `success` at zero means this event has not
            reached you yet.
          example: 1
        last_attempt_status:
          type: string
          description: >-
            How the most recent attempt ended. `pending`: queued and not yet
            sent. `succeeded`: your endpoint answered with a 2xx. `failed`: your
            endpoint answered with a non-2xx or could not be reached. It is
            `null` when no attempt has been recorded yet.
          example: succeeded
          nullable: true
        last_attempt_http_status:
          type: integer
          nullable: true
          description: >-
            The HTTP status code your endpoint returned on the most recent
            attempt. It is `null` when the connection never completed, for
            example on a DNS failure or a timeout, which is what distinguishes a
            transport failure from a rejection.
          example: 200
        last_attempt_at:
          type: string
          description: >-
            When the most recent attempt was made, as an ISO 8601 timestamp in
            UTC. It is `null` when no attempt has been recorded yet.
          example: '2026-03-09T10:02:41.000Z'
          nullable: true
        last_attempt_error:
          type: string
          nullable: true
          description: >-
            Why the most recent attempt failed, as a short diagnostic string you
            can act on, for example a timeout or a TLS failure. It is `null`
            when the attempt succeeded.
          example: null
      required:
        - event_id
        - event_type
        - attempts
        - success
        - failed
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