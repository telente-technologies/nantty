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

# Create a virtual account

> Creates a fixed bank account number in one currency, or returns the virtual account that already exists for that currency. Send `bank_code` to choose the bank that holds it. See [Virtual accounts](/guides/virtual-accounts/overview) for capability setup, requirements, choosing a bank, deposits, and fees.



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/virtual-accounts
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
  /v1/virtual-accounts:
    post:
      tags:
        - Virtual Accounts
      summary: Create a virtual account
      description: >-
        Creates a fixed bank account number in one currency, or returns the
        virtual account that already exists for that currency. Send `bank_code`
        to choose the bank that holds it. See [Virtual
        accounts](/guides/virtual-accounts/overview) for capability setup,
        requirements, choosing a bank, deposits, and fees.
      operationId: createVirtualAccount
      parameters:
        - name: X-Account-Id
          in: header
          required: false
          schema:
            type: string
          description: >-
            Connected account to create the virtual account for. Omit to create
            one for the account that owns the API key.
          example: acct_3Wq8ZfT1yHnJ5sVe
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateVirtualAccountRequest'
            example:
              currency: NGN
              bank_code: '090645'
      responses:
        '200':
          description: >-
            Virtual account created, or the existing virtual account for the
            requested currency.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/VirtualAccountResponse'
              example:
                id: va_8Hs2kQ4mZpXv
                currency: NGN
                account_number: '9902847361'
                account_name: Ada Stores
                bank_name: Nombank MFB
                bank_code: '090645'
                status: active
                created_at: '2026-09-22T09:14:02.000Z'
        '400':
          description: >-
            The account number was not created. `error_code` says why:


            - `VIRTUAL_ACCOUNT_BANK_UNAVAILABLE`: the bank you chose with
            `bank_code` is switched off for now. Pick another bank, or leave
            `bank_code` out.

            - `VIRTUAL_ACCOUNT_REFUSED`: the bank refused, or was down. `detail`
            gives the reason. When you chose the bank, we do not try another
            one. Wait a minute and retry, or pick another bank.

            - `VIRTUAL_ACCOUNT_CURRENCY_NOT_SUPPORTED`: we do not issue numbers
            in that currency. Send `NGN`.

            - `VALIDATION_ERROR`: a field is invalid, such as a `bank_code` not
            on the list.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              examples:
                The bank you chose is switched off:
                  value:
                    detail: >-
                      Nombank MFB is not available right now. Pick another bank,
                      or leave bank_code out and we will pick one.
                    error_code: VIRTUAL_ACCOUNT_BANK_UNAVAILABLE
                The bank you chose is down:
                  value:
                    detail: >-
                      The bank could not make an account number right now.
                      Please try again in a minute.
                    error_code: VIRTUAL_ACCOUNT_REFUSED
                Currency not supported:
                  value:
                    detail: Virtual accounts are not available in USD
                    error_code: VIRTUAL_ACCOUNT_CURRENCY_NOT_SUPPORTED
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
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '404':
          $ref: '#/components/responses/NotFound'
        '422':
          $ref: '#/components/responses/RequirementValidationFailed'
        '429':
          $ref: '#/components/responses/TooManyRequests'
        '500':
          $ref: '#/components/responses/InternalServerError'
      security:
        - ApiKeyAuth:
            - virtual_accounts:write
components:
  schemas:
    CreateVirtualAccountRequest:
      type: object
      required:
        - currency
      properties:
        currency:
          type: string
          minLength: 3
          maxLength: 3
          description: >-
            Three-letter ISO 4217 code for the money the account accepts, e.g.
            `NGN`. `NGN` is the only currency issued today; any other value is
            rejected with `VIRTUAL_ACCOUNT_CURRENCY_NOT_SUPPORTED`. There is no
            default, because the currency decides what the number can receive.
          example: NGN
        bank_code:
          type: string
          enum:
            - '090645'
            - '110072'
          description: >-
            The bank to hold the number: `090645` (Nombank MFB) or `110072`
            (Bank78 MFB). Leave it out, or send an empty string, and we pick a
            bank, trying another if the first is down. A bank you pick is never
            swapped: if it can't make the number, you get an error. Only used
            the first time. A number you already have keeps its bank.
          example: '090645'
    VirtualAccountResponse:
      type: object
      description: >-
        A fixed bank account number belonging to your platform or a connected
        account. It does not expire and can receive deposits at any time.
      properties:
        id:
          type: string
          description: >-
            Unique identifier for the virtual account, prefixed `va_`. It
            appears at `payment_method_details.bank_transfer.virtual_account.id`
            on each payment received through this account.
          example: va_8Hs2kQ4mZpXv
        currency:
          type: string
          description: >-
            Three-letter ISO 4217 code for the money this account accepts, e.g.
            `NGN`. Money sent in any other currency cannot reach it.
          example: NGN
        account_number:
          type: string
          description: >-
            The account number the sender enters in their banking app. Show it
            with `bank_name` so the sender can select the correct destination.
          example: '9902847361'
        account_name:
          type: string
          nullable: true
          description: >-
            The name a sender sees on the account in their banking app: the
            account's business name. Show it beside `account_number` and
            `bank_name` so senders can confirm they have the right account.
            `null` only on some accounts issued before October 2026.
          example: Ada Stores
        bank_name:
          type: string
          description: >-
            The bank that issued the number, as the sender sees it in their
            banking app. Read it from this field rather than storing one name,
            because accounts created later can be issued by a different bank.
          example: Nombank MFB
        bank_code:
          type: string
          nullable: true
          description: >-
            The code of the bank that holds the number, from the same list you
            send as `bank_code`: `090645` or `110072`. A number at a bank we no
            longer list keeps that bank's code. Older numbers may still hold the
            issuing provider's own code, or `null`.
          example: '090645'
        status:
          type: string
          enum:
            - active
            - inactive
          description: >-
            Whether the virtual account is in use. `active`: the number appears
            in reads and accepts deposits. `inactive`: the number no longer
            appears in reads, but deposits sent to it are still received.
          example: active
        created_at:
          type: string
          format: date-time
          description: ISO 8601 timestamp of when the account number was issued.
          example: '2026-09-22T09:14:02.000Z'
      required:
        - id
        - currency
        - account_number
        - bank_name
        - status
        - created_at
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
    RequirementValidationFailed:
      description: >-
        One or more submitted fields failed validation. `missing_fields` names
        every field key that has to be corrected or supplied, and
        `missing_documents` names the documents still outstanding. Fix the named
        keys and resubmit; nothing from a rejected submission is persisted.
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
          example:
            detail: Submission has missing or invalid required fields
            error_code: VALIDATION_FAILED
            missing_fields:
              - company.registration_number
            missing_documents: []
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