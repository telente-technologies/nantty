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

# List capabilities

> List every capability applicable to the account, including ones never asked for (`unrequested`). This endpoint still uses the old capability names; read `capabilities` on [the account](/api-reference/accounts/get-an-account) for the new names and `status_details`. See [Every change](/connect/migrate/changes#capability-names).



## OpenAPI

````yaml /docs/openapi/openapi.json get /v1/accounts/{account_id}/capabilities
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
  /v1/accounts/{account_id}/capabilities:
    get:
      tags:
        - Accounts
      summary: List capabilities
      description: >-
        List every capability applicable to the account, including ones never
        asked for (`unrequested`). This endpoint still uses the old capability
        names; read `capabilities` on [the
        account](/api-reference/accounts/get-an-account) for the new names and
        `status_details`. See [Every
        change](/connect/migrate/changes#capability-names).
      operationId: listCapabilities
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
          description: The account's capabilities.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConnectedAccountCapabilitiesResponse'
              example:
                items:
                  - name: payouts
                    status: active
                    requested: true
                    status_details: null
                  - name: transfers
                    status: restricted
                    requested: true
                    status_details:
                      - code: platform_disabled
                        resolution: Contact support to re-enable this capability.
                        message: This capability was disabled by the platform.
                  - name: conversions
                    status: unrequested
                    requested: false
                    status_details: null
                  - name: connect
                    status: unrequested
                    requested: false
                    status_details: null
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
      security:
        - ApiKeyAuth:
            - connected_accounts:read
components:
  schemas:
    ConnectedAccountCapabilitiesResponse:
      type: object
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/ConnectedAccountCapability'
          description: >-
            Every capability applicable to the account, including ones it has
            never requested. Capabilities the account is not eligible to hold at
            all are omitted rather than returned as `unsupported`.
    ConnectedAccountCapability:
      type: object
      properties:
        name:
          type: string
          enum:
            - payouts
            - transfers
            - conversions
            - card_collection
            - ngn_card_collection
            - bank_transfer
            - mobile_money
            - crypto
            - virtual_accounts
            - connect
          description: >-
            The capability, under the old API's names for now: `payouts`,
            `transfers` (new name `platform_transfers`), `conversions`,
            `card_collection` (`usd_card_payments`), `ngn_card_collection`
            (`ngn_card_payments`), `bank_transfer`
            (`ngn_bank_transfer_payments`), `mobile_money`
            (`mobile_money_payments`), `crypto` (`crypto_payments`),
            `virtual_accounts` (`ngn_virtual_accounts`). Read `capabilities` on
            the account for the new names. See [Every
            change](/connect/migrate/changes#capability-names).
          example: payouts
        status:
          type: string
          enum:
            - active
            - pending
            - restricted
            - unrequested
            - unsupported
          description: >-
            Whether the account may perform this action. `active`: enabled, and
            the only value that authorizes anything. `pending`: requested or
            submitted, awaiting review. `restricted`: not enabled, and the
            default. `unrequested`: no record exists for this capability, which
            differs from `restricted` in that it was never asked for.
            `unsupported`: the account is not eligible for this capability at
            all.
          example: active
        requested:
          type: boolean
          description: >-
            Whether the account ever requested this capability. A `restricted`
            capability that was requested is in progress; one that was never
            requested is outside the account's setup.
          example: true
        status_details:
          type: array
          nullable: true
          items:
            $ref: '#/components/schemas/CapabilityStatusDetail'
          description: >-
            Why the capability is not active. `null` when the capability is
            `active`, meaning there is nothing to explain.
        goes_live_automatically:
          type: boolean
          description: >-
            `true` when the capability switches on by itself once its checks
            pass. `false` when it also waits for our team. See [How a capability
            goes live](/connect/capabilities#how-a-capability-goes-live).
          example: true
        international:
          type: boolean
          description: >-
            Only on `payouts`, and left out of every other capability. `true`
            when the account can be paid out to mobile money and to banks
            outside Nigeria. See [International
            payouts](/connect/capabilities#international-payouts).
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
    CapabilityStatusDetail:
      type: object
      properties:
        code:
          type: string
          description: >-
            Why the capability is not active. `restricted`:
            `requirements_past_due`, `restricted_other`. `pending`:
            `requirements_pending_verification`, `determining_status`.
            `unsupported`: `unsupported_country`, `unsupported_entity_type`,
            `unsupported_business`. `rejected`: `rejected_fraud`,
            `rejected_incomplete_verification`, `rejected_suspicious_identity`,
            `rejected_duplicate_account`, `rejected_listed`,
            `rejected_terms_of_service`, `rejected_other`, and, when you
            rejected it, `rejected_platform_fraud`,
            `rejected_platform_terms_of_service`, `rejected_platform_other`.
            Some capabilities can still carry older codes such as
            `requirements_outstanding`. The list of codes is being shortened;
            see [Every change](/connect/migrate/changes).
          example: requirements_past_due
        resolution:
          type: string
          nullable: true
          description: >-
            What can be done: `provide_info` (give what `requirements` asks),
            `contact_support` (contact us), `no_resolution` (nothing the account
            can do).
          example: provide_info
          enum:
            - provide_info
            - contact_support
            - no_resolution
        message:
          type: string
          nullable: true
          description: >-
            A sentence for people, when we have one. Branch on `code` and
            `resolution`, not on this.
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