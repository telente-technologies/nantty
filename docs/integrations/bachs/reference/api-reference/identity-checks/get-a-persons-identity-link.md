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

# Get a person's identity link

> Returns the link where one person does their own identity check: a photo of their ID and a selfie, on their own phone. Nobody uploads someone else's ID, because a document can be genuine and belong to someone else; only a live face says whose it is. The link lets that one person do only their own check, so you can send it by email or message, or have us email it. It is the same link every time you ask, until you replace it. Requires `connected_accounts:write`. See [Identity checks](/connect/reference/fields#identity-checks).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/accounts/{account_id}/persons/{person_id}/identity_link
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
  /v1/accounts/{account_id}/persons/{person_id}/identity_link:
    post:
      tags:
        - Identity checks
      summary: Get a person's identity link
      description: >-
        Returns the link where one person does their own identity check: a photo
        of their ID and a selfie, on their own phone. Nobody uploads someone
        else's ID, because a document can be genuine and belong to someone else;
        only a live face says whose it is. The link lets that one person do only
        their own check, so you can send it by email or message, or have us
        email it. It is the same link every time you ask, until you replace it.
        Requires `connected_accounts:write`. See [Identity
        checks](/connect/reference/fields#identity-checks).
      operationId: createPersonIdentityLink
      parameters:
        - name: account_id
          in: path
          required: true
          schema:
            type: string
          description: >-
            The account to act on. It must be one of your own accounts; any
            other ID returns `404` so the response never confirms that an
            unrelated account exists.
          example: acct_3Wq8ZfT1yHnJ5sVe
        - name: person_id
          in: path
          required: true
          schema:
            type: string
          description: >-
            The person on the account, as `GET
            /v1/accounts/{account_id}/persons` lists them.
          example: per_7c21e5a0
      responses:
        '200':
          description: The person's link.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/IdentityLink'
              example:
                person_id: per_7c21e5a0
                link: https://app.bachs.io/verify/Xk2fP9qLw7RtZ5yVc3nB8mHd4sJ6aE1u
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          description: >-
            Your account may not act as a platform
            (`CONNECT_CAPABILITY_NOT_ENABLED`), for example because it was
            rejected, or it is an individual that must upgrade to a business
            first (`CONNECT_NEEDS_A_BUSINESS`).
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              example:
                detail: Connect is not available for this account. Contact support.
                error_code: CONNECT_CAPABILITY_NOT_ENABLED
        '404':
          description: >-
            The account is not one of yours (`NOT_FOUND`), or the person is not
            on it (`PERSON_NOT_FOUND`). An account on the old Connect has no
            identity links and also returns `PERSON_NOT_FOUND`.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              example:
                detail: Person not found
                error_code: PERSON_NOT_FOUND
      security:
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    IdentityLink:
      type: object
      required:
        - person_id
        - link
      properties:
        person_id:
          type: string
          description: The person the link is for.
          example: per_7c21e5a0
        link:
          type: string
          description: Where the person does their own identity check, on a Bachs page.
          example: https://app.bachs.io/verify/Xk2fP9qLw7RtZ5yVc3nB8mHd4sJ6aE1u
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