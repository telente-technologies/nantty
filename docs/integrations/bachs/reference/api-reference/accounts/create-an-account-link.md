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

# Create an account link

> Make a link to one of our hosted pages for the account. Make it when the person taps your button and send them to its `url` straight away: it runs out in a few minutes and opens once. A new link leaves older ones alone. Onboarding links are only for accounts that take payments or whose losses Bachs covers; an account that only receives money from you gets a `payout_destination` link. See [Onboarding](/connect/onboarding).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/accounts/{account_id}/account-links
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
  /v1/accounts/{account_id}/account-links:
    post:
      tags:
        - Accounts
      summary: Create an account link
      description: >-
        Make a link to one of our hosted pages for the account. Make it when the
        person taps your button and send them to its `url` straight away: it
        runs out in a few minutes and opens once. A new link leaves older ones
        alone. Onboarding links are only for accounts that take payments or
        whose losses Bachs covers; an account that only receives money from you
        gets a `payout_destination` link. See [Onboarding](/connect/onboarding).
      operationId: createAccountLink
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
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateAccountLinkRequest'
            example:
              type: onboarding
              refresh_url: https://adastores.example/connect/refresh
              return_url: https://adastores.example/connect/return
      responses:
        '200':
          description: >-
            Account link created. `url` is returned only here and cannot be read
            back.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/AccountLinkResponse'
              example:
                id: alnk_3b7e12c9d4a05f68b1c2
                object: connected_account_link
                account: acct_3Wq8ZfT1yHnJ5sVe
                type: onboarding
                created: '2026-08-07T11:04:22.518Z'
                expires_at: '2026-09-06T11:04:22.518Z'
                url: >-
                  https://connect.bachs.io/setup/c/acct_3Wq8ZfT1yHnJ5sVe/al_kQ2v8nS1xJd0pR7mLtY4wZ6aHb3cFg9e
                previous_link_superseded: false
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '404':
          $ref: '#/components/responses/NotFound'
      security:
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    CreateAccountLinkRequest:
      type: object
      required:
        - type
        - refresh_url
        - return_url
      properties:
        type:
          type: string
          enum:
            - onboarding
            - update
            - liveness
            - payout_destination
          description: >-
            What the link opens. `onboarding`: our onboarding page, for an
            account that takes payments or whose losses Bachs covers; for an
            account that only receives money from you it returns `400
            ONBOARDING_LINK_IS_FOR_SELLERS`. `update`: the same page, to fix or
            add details later. `payout_destination`: one page where the
            account's person says where they are paid. `liveness`: the old
            selfie link; use the person's identity link instead.
          example: onboarding
        refresh_url:
          type: string
          format: uri
          description: >-
            Where the account holder is sent when the link is no longer usable,
            for example after it expired. Issue a fresh link from the page you
            point at, because the original URL cannot be revived.
          example: https://adastores.example/connect/refresh
        return_url:
          type: string
          format: uri
          description: >-
            Where the account holder is sent when they finish or abandon the
            flow. Arriving here is not proof that onboarding completed, so
            confirm from the `account.updated` event rather than from the
            redirect.
          example: https://adastores.example/connect/return
        collection_options:
          type: object
          nullable: true
          additionalProperties: true
          description: >-
            Options carried through to the hosted flow and handed back unchanged
            when the link is opened. Omit it unless you were given specific keys
            to send.
    AccountLinkResponse:
      type: object
      properties:
        id:
          type: string
          description: Unique identifier for the account link.
          example: alnk_3b7e12c9d4a05f68b1c2
        object:
          type: string
          enum:
            - connected_account_link
          description: >-
            Always `connected_account_link`, so a mixed webhook or log stream
            can be routed on type.
          example: connected_account_link
        account:
          type: string
          description: The account this link onboards.
          example: acct_3Wq8ZfT1yHnJ5sVe
        type:
          type: string
          enum:
            - onboarding
            - update
            - liveness
            - payout_destination
          description: >-
            What the link opens. `onboarding`: our onboarding page, for an
            account that takes payments or whose losses Bachs covers; for an
            account that only receives money from you it returns `400
            ONBOARDING_LINK_IS_FOR_SELLERS`. `update`: the same page, to fix or
            add details later. `payout_destination`: one page where the
            account's person says where they are paid. `liveness`: the old
            selfie link; use the person's identity link instead.
          example: onboarding
        created:
          type: string
          format: date-time
          description: When the link was issued, ISO 8601 in UTC.
          example: '2026-08-07T11:04:22.518Z'
        expires_at:
          type: string
          format: date-time
          description: >-
            When the link runs out if it is not opened: a few minutes after it
            is made. Then the person lands on your `refresh_url`, where you make
            a new link.
          example: '2026-08-07T11:09:22.518Z'
        url:
          type: string
          description: >-
            Send the person here straight away, from your app. The link opens
            once; reloading the page in the same session still works. Never
            email it to be opened later. Returned only on this response.
          example: >-
            https://connect.bachs.io/setup/c/acct_3Wq8ZfT1yHnJ5sVe/al_kQ2v8nS1xJd0pR7mLtY4wZ6aHb3cFg9e
        previous_link_superseded:
          type: boolean
          description: >-
            Always `false` on the new Connect: a new link leaves older ones
            alone, and each runs out on its own.
          example: false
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