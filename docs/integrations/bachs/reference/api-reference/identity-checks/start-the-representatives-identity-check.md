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

# Start the representative's identity check

> Returns the link to give the account's representative, opening a check when one is needed. Asking again while a check is open, or while our team is checking it, returns that check unchanged with the same link, so a person is never sent two links. A new check opens only when the last one has to be done again. You do not check anyone yourself: the person photographs their ID and takes a selfie on their own phone. Requires `connected_accounts:write`. See [Identity checks](/connect/reference/fields#identity-checks).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/accounts/{account_id}/identity_check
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
  /v1/accounts/{account_id}/identity_check:
    post:
      tags:
        - Identity checks
      summary: Start the representative's identity check
      description: >-
        Returns the link to give the account's representative, opening a check
        when one is needed. Asking again while a check is open, or while our
        team is checking it, returns that check unchanged with the same link, so
        a person is never sent two links. A new check opens only when the last
        one has to be done again. You do not check anyone yourself: the person
        photographs their ID and takes a selfie on their own phone. Requires
        `connected_accounts:write`. See [Identity
        checks](/connect/reference/fields#identity-checks).
      operationId: startConnectedIdentityCheck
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
      responses:
        '200':
          description: >-
            The representative's check, with its link while they have something
            to do.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConnectedIdentityCheck'
              example:
                id: idc_5Rm8tW2qKx7Np3Lz
                person: per_7c21e5a0
                status: waiting_on_person
                link: https://verify.example.com/session/5Rm8tW2qKx7Np3Lz
                note: null
                updated_at: '2026-12-08T10:22:40Z'
        '400':
          description: >-
            The account has no representative yet (`NO_REPRESENTATIVE_YET`): add
            their name and date of birth first, because there is nobody to
            compare the ID with. Or a check could not be opened right now
            (`IDENTITY_CHECKS_DOWN`, `IDENTITY_PROVIDER_REFUSED`); nothing was
            changed, so try again later.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              example:
                detail: Add your name and date of birth before the identity check
                error_code: NO_REPRESENTATIVE_YET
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
          $ref: '#/components/responses/NotFound'
        '502':
          description: >-
            The identity check service did not answer
            (`IDENTITY_PROVIDER_UNAVAILABLE`). Nothing was changed. Try again in
            a minute.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              example:
                detail: Nothing was changed. Try again in a minute.
                error_code: IDENTITY_PROVIDER_UNAVAILABLE
      security:
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    ConnectedIdentityCheck:
      type: object
      description: >-
        The representative's identity check, and the link to give them. The
        person does the check themselves: a photo of their ID and a selfie, on
        their own phone.
      required:
        - status
      properties:
        id:
          type: string
          nullable: true
          description: The check's ID. Null before one is started.
          example: idc_5Rm8tW2qKx7Np3Lz
        person:
          type: string
          nullable: true
          description: >-
            The person the check is about: the account's representative. Null
            when the account has none yet.
          example: per_7c21e5a0
        status:
          type: string
          enum:
            - none
            - waiting_on_person
            - in_review
            - approved
            - declined
            - not_finished
            - id_expired
          description: >-
            `none`: no check yet. `waiting_on_person`: the person has the link
            and has not finished. `in_review`: our team is checking it.
            `approved` or `declined`: decided. `not_finished`: the person left,
            or the link ran out. `id_expired`: the ID has run out. After
            `declined`, `not_finished` or `id_expired`, ask again for a new
            link.
          example: waiting_on_person
        link:
          type: string
          nullable: true
          description: >-
            Where to send the person. Present only while they still have
            something to do there.
          example: https://verify.example.com/session/5Rm8tW2qKx7Np3Lz
        note:
          type: string
          nullable: true
          description: >-
            What to do when the identity requirement is turned down: correct the
            name or date of birth on the account, or do the check again. An
            `approved` check can still carry one.
          example: null
        updated_at:
          type: string
          format: date-time
          nullable: true
          description: When the check was decided, or else when it started.
          example: '2026-12-08T10:22:40Z'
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