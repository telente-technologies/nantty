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

# Retrieve an endpoint event

> Retrieve one event's full payload and delivery attempts for a specific endpoint. Requires the `webhooks:read` scope.



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/webhooks/endpoints/{endpoint_id}/events/{event_id}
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
  /v1/webhooks/endpoints/{endpoint_id}/events/{event_id}:
    get:
      tags:
        - Webhooks
      summary: Retrieve an endpoint event
      description: >-
        Retrieve one event's full payload and delivery attempts for a specific
        endpoint. Requires the `webhooks:read` scope.
      operationId: getWebhookEndpointEvent
      parameters:
        - name: endpoint_id
          in: path
          required: true
          schema:
            type: string
          description: The webhook endpoint's ID.
          example: whe_1a2b3c4d5e
        - name: event_id
          in: path
          required: true
          schema:
            type: string
          description: The event's ID.
          example: evt_1a2b3c4d5e
      responses:
        '200':
          description: The event with its payload and attempts.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/WebhookEventDetail'
              example:
                event_id: evt_5d50b401e3e47948235c374ae57b8807
                event_type: customer.created
                entity_type: customer
                entity_id: cust_9ae63038729d2d6b793423bdbc27c19a
                created_at: '2026-03-09T10:00:00.000Z'
                payload:
                  id: evt_5d50b401e3e47948235c374ae57b8807
                  type: customer.created
                  created_at: '2026-03-09T10:00:00.000Z'
                  organization_id: acct_MxIFSNnNbZ1N4jaP
                  data:
                    customer_id: cust_9ae63038729d2d6b793423bdbc27c19a
                    email: ada@example.com
                    name: Ada Okafor
                    phone_number: '+2348012345678'
                    metadata:
                      signup_source: web
                    billing_address:
                      line1: 14 Marina Road
                      line2: null
                      city: Lagos
                      state: Lagos
                      postal_code: '101241'
                      country: NG
                    created_at: '2026-03-09T10:00:00.000Z'
                    updated_at: '2026-03-09T10:00:00.000Z'
                attempts:
                  - attempt_id: wha_8e42bc52310ceff8bed0ff7664efd4ed
                    attempt_no: 2
                    status: succeeded
                    callback_url: https://api.example.com/webhooks/bachs
                    http_status: 200
                    response_snippet: '{"received":true}'
                    last_error: null
                    created_at: '2026-03-09T10:02:41.000Z'
                    updated_at: '2026-03-09T10:02:41.000Z'
                  - attempt_id: wha_5566022efc62628d4098bb7ea1598837
                    attempt_no: 1
                    status: failed
                    callback_url: https://api.example.com/webhooks/bachs
                    http_status: 503
                    response_snippet: Service Unavailable
                    last_error: Endpoint returned HTTP 503
                    created_at: '2026-03-09T10:00:02.000Z'
                    updated_at: '2026-03-09T10:00:12.000Z'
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
    WebhookEventDetail:
      type: object
      description: A webhook event with its full payload and delivery attempts.
      properties:
        event_id:
          type: string
          description: >-
            Identifies this event everywhere it appears, including as `id`
            inside the delivered payload, so you can use it as your
            deduplication key when you process a redelivery.
          example: evt_5d50b401e3e47948235c374ae57b8807
        event_type:
          type: string
          description: >-
            What happened, in `resource.action` form, for example
            `customer.created` or `payout.paid`. Branch on this before reading
            `payload`.
          example: customer.created
        entity_type:
          type: string
          description: >-
            The kind of resource the event is about, for example `customer`,
            `charge`, `payout`, `refund`, or `checkout`. It is `null` when the
            event carries no identifiable resource.
          example: customer
          nullable: true
        entity_id:
          type: string
          description: >-
            The identifier of the resource named by `entity_type`, matching the
            id you would use to fetch that resource from its own endpoint. It is
            `null` when the event carries no identifiable resource.
          example: cust_9ae63038729d2d6b793423bdbc27c19a
          nullable: true
        created_at:
          type: string
          description: >-
            When the event was recorded, as an ISO 8601 timestamp in UTC. This
            is the moment the change happened, not the moment it was delivered.
          example: '2026-03-09T10:00:00.000Z'
        payload:
          type: object
          description: >-
            The exact JSON body sent to your endpoint, byte for byte. It wraps
            the resource in an envelope of `id`, `type`, `created_at`,
            `organization_id`, and `data`, and adds `account` when the event
            came from an account you own. Replay this against your handler to
            reproduce a delivery.
        attempts:
          type: array
          description: >-
            Every delivery attempt made for this event, newest attempt number
            first. Read the first entry to see the current state and the rest to
            see what your endpoint returned on earlier tries.
          items:
            $ref: '#/components/schemas/WebhookEventAttempt'
      required:
        - event_id
        - event_type
        - created_at
        - payload
        - attempts
    WebhookEventAttempt:
      type: object
      description: A single delivery attempt for an event.
      properties:
        attempt_id:
          type: string
          description: >-
            Identifies this single delivery attempt. Quote it when you contact
            support about a delivery you cannot account for.
          example: wha_8e42bc52310ceff8bed0ff7664efd4ed
        attempt_no:
          type: integer
          description: >-
            Where this attempt sits in the retry sequence for the event,
            starting at `1` for the original send. A high number means the event
            has been retried repeatedly and your endpoint has been rejecting it.
          example: 2
        status:
          type: string
          description: >-
            How this attempt ended. `pending`: queued and not yet sent.
            `succeeded`: your endpoint answered with a 2xx. `failed`: your
            endpoint answered with a non-2xx or could not be reached, and the
            event is retried on a backoff.
          example: succeeded
        callback_url:
          type: string
          description: >-
            The URL this attempt was sent to, captured at send time, so an
            attempt made before you changed the endpoint's `url` still shows
            where it actually went. It is `null` on attempts recorded without a
            resolved destination.
          format: uri
          example: https://api.example.com/webhooks/bachs
          nullable: true
        http_status:
          type: integer
          description: >-
            The HTTP status code your endpoint returned. It is `null` when the
            request never completed, for example on a DNS failure or a timeout,
            which is how you tell a transport failure from a rejection.
          example: 200
          nullable: true
        response_snippet:
          type: string
          description: >-
            The first part of your endpoint's response body, kept so you can see
            what your own handler replied without adding logging on your side.
            It is `null` when no response body was received.
          example: '{"received":true}'
          nullable: true
        last_error:
          type: string
          description: >-
            Why this attempt failed, as a short diagnostic string you can act
            on, for example a timeout, a TLS failure, or the rejecting status
            code. It is `null` when the attempt succeeded.
          example: null
          nullable: true
        created_at:
          type: string
          description: When the attempt was queued, as an ISO 8601 timestamp in UTC.
          example: '2026-03-09T10:02:41.000Z'
        updated_at:
          type: string
          description: >-
            When the attempt reached its final status, as an ISO 8601 timestamp
            in UTC. Subtract `created_at` from it to see how long your endpoint
            took to answer.
          example: '2026-03-09T10:02:41.000Z'
      required:
        - attempt_id
        - attempt_no
        - status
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