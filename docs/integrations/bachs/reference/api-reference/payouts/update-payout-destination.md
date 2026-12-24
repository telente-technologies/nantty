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

# Update Payout Destination

> Update a destination: rename it, (de)promote it as a payout schedule's default, or restate where money lands.

`name` and `is_default` alone are safe: neither touches review status, since the default can only ever be one of your own approved destinations. Sending any routing detail (currency, type, account, wallet or phone) restates the destination in full, the same shape as `POST`; omitted routing fields fall back to what is already stored. Changing an account number, bank code, wallet, network, or phone number this way checks the destination again as if it were new, because the approval it holds was granted for the old details. It goes back to review only for a crypto wallet for an account based in Nigeria, or a destination that was rejected.

Common errors:
- `400 VALIDATION_ERROR`: neither `name` nor `is_default` sent, or an invalid payload for the destination type. Resolution: validate request fields and retry.
- `401 UNAUTHORIZED`: API key is missing, invalid, or revoked. Resolution: use a valid API key in the `Authorization` header.
- `404 NOT_FOUND`: `destination_id` was not found. Resolution: verify destination ID and retry.



## OpenAPI

````yaml /docs/openapi/openapi.json patch /v1/payouts/destinations/{destination_id}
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
  /v1/payouts/destinations/{destination_id}:
    patch:
      tags:
        - Payouts
      summary: Update Payout Destination
      description: >-
        Update a destination: rename it, (de)promote it as a payout schedule's
        default, or restate where money lands.


        `name` and `is_default` alone are safe: neither touches review status,
        since the default can only ever be one of your own approved
        destinations. Sending any routing detail (currency, type, account,
        wallet or phone) restates the destination in full, the same shape as
        `POST`; omitted routing fields fall back to what is already stored.
        Changing an account number, bank code, wallet, network, or phone number
        this way checks the destination again as if it were new, because the
        approval it holds was granted for the old details. It goes back to
        review only for a crypto wallet for an account based in Nigeria, or a
        destination that was rejected.


        Common errors:

        - `400 VALIDATION_ERROR`: neither `name` nor `is_default` sent, or an
        invalid payload for the destination type. Resolution: validate request
        fields and retry.

        - `401 UNAUTHORIZED`: API key is missing, invalid, or revoked.
        Resolution: use a valid API key in the `Authorization` header.

        - `404 NOT_FOUND`: `destination_id` was not found. Resolution: verify
        destination ID and retry.
      operationId: updatePayoutDestination
      parameters:
        - name: destination_id
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UpdatePayoutDestinationRequest'
            example:
              name: Treasury NGN Account
      responses:
        '200':
          description: Success
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PayoutDestinationResponse'
              example:
                id: pd_7Kq2mNv4XbR9dLc0
                name: Treasury NGN Account
                type: bank_account
                currency: NGN
                status: pending_review
                status_reason: null
                is_usable: false
                is_default: false
                account_number: '0123456789'
                account_name: JOHN DOE
                bank_code: '058'
                bank_name: Guaranty Trust Bank
                phone_number: null
                mobile_provider: null
                wallet_address: null
                network: null
                reviewed_at: null
                created_at: '2026-01-24T14:30:00.000Z'
                updated_at: '2026-02-22T14:30:00.000Z'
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
        - ApiKeyAuth:
            - payouts:write
components:
  schemas:
    UpdatePayoutDestinationRequest:
      type: object
      description: >-
        The one update a destination allows. `name` and `is_default` alone are
        safe: a rename touches no routing column, and the default can only ever
        be one of your own approved destinations. Sending any field below
        restates the destination in full, the same shape as `POST`; omitted
        routing fields fall back to what is already stored. Changing an account
        number, bank code, wallet, network or phone number this way checks the
        destination again as if it were new, because the approval it holds was
        granted for the old details. It goes back to review only for a crypto
        wallet for an account based in Nigeria, or a destination that was
        rejected.
      properties:
        name:
          type: string
          nullable: true
          maxLength: 255
          minLength: 1
          description: The new name for this destination.
          example: Treasury NGN Account
        is_default:
          type: boolean
          nullable: true
          description: >-
            Make this the destination a payout schedule pays out to for its
            currency. Setting it demotes the previous default; false clears it.
            Ignored if this request also changes where money lands and the new
            details have to wait for review.
          example: true
        currency:
          type: string
          nullable: true
          maxLength: 10
          description: >-
            Currency code this destination accepts (e.g., 'NGN', 'USD',
            'USDT_TRC20').
          example: null
        type:
          type: string
          nullable: true
          description: >-
            Type of payout destination: `bank_account`, `mobile_money`, or
            `crypto_wallet`.
          example: null
        destination_type:
          type: string
          nullable: true
          description: Alias for `type`. `type` wins if both are sent.
          example: null
        account_number:
          type: string
          nullable: true
          maxLength: 50
          description: >-
            Account number for bank routes that use one. EUR SEPA uses iban; CAD
            Interac to email uses interac_email.
          example: null
        account_name:
          type: string
          nullable: true
          maxLength: 255
          description: >-
            Account holder name required for international bank routing. For
            NGN, the bank resolves the name and ignores a supplied value.
          example: Example account holder
        bank_code:
          type: string
          nullable: true
          maxLength: 20
          description: >-
            Supported local bank code from List Banks for the destination
            country. International schemes use their currency-specific routing
            fields.
          example: null
        bank_name:
          type: string
          nullable: true
          maxLength: 255
          description: >-
            Bank name for international bank routing. For NGN, it is resolved
            from the bank.
          example: Example bank
        phone_number:
          type: string
          nullable: true
          maxLength: 20
          description: Phone number for the mobile money account.
          example: null
        mobile_provider:
          type: string
          nullable: true
          maxLength: 50
          description: Mobile money provider (e.g., 'MTN', 'Vodafone').
          example: null
        wallet_address:
          type: string
          nullable: true
          maxLength: 255
          description: Cryptocurrency wallet address.
          example: null
        network:
          type: string
          nullable: true
          maxLength: 50
          description: >-
            Blockchain network. Optional when the currency already names its
            network (e.g. USDT_TRC20).
          example: null
        metadata:
          type: object
          nullable: true
          additionalProperties: true
          description: Additional custom metadata to associate with this destination.
          example: null
        sort_code:
          type: string
          nullable: true
          maxLength: 12
          description: GBP sort code, six digits; spaces and dashes are normalized.
        iban:
          type: string
          nullable: true
          maxLength: 50
          description: IBAN for a EUR SEPA bank destination.
        swift_bic:
          type: string
          nullable: true
          maxLength: 20
          description: >-
            Bank BIC, 8 or 11 characters, for EUR SEPA. This does not select
            SWIFT; SWIFT payouts are not currently offered.
        routing_number:
          type: string
          nullable: true
          maxLength: 15
          description: Nine-digit US ABA routing number for USD ACH, Wire or RTP.
        bank_address:
          $ref: '#/components/schemas/PayoutBankAddress'
          nullable: true
          description: >-
            US bank branch address required for USD bank destinations. This is
            separate from the account holder address.
        institution_number:
          type: string
          nullable: true
          maxLength: 8
          description: >-
            Three-digit Canadian institution number for EFT or Interac to a bank
            account.
        transit_number:
          type: string
          nullable: true
          maxLength: 10
          description: >-
            Five-digit Canadian transit number for EFT or Interac to a bank
            account.
        interac_email:
          type: string
          nullable: true
          maxLength: 255
          description: Destination email for CAD Interac using interac_email.
        scheme:
          type: string
          nullable: true
          description: >-
            Choose ach, wire or rtp for USD; eft, interac_account or
            interac_email for CAD. Leave out for GBP and EUR. SWIFT payouts are
            not currently offered.
    PayoutDestinationResponse:
      type: object
      description: >-
        Response containing payout destination details (bank account, mobile
        money, or crypto wallet).
      required:
        - id
        - name
        - type
        - currency
        - status
      properties:
        id:
          type: string
          description: >-
            Unique identifier for this payout destination. Use this ID when
            creating payouts.
          example: pd_7Kq2mNv4XbR9dLc0
        name:
          type: string
          description: >-
            User-friendly name for this destination. Helps you identify
            destinations in your system.
          example: My GTBank Savings
        type:
          type: string
          enum:
            - bank_account
            - mobile_money
            - crypto_wallet
          description: >-
            Type of payout destination: `bank_account`, `mobile_money`, or
            `crypto_wallet`. Determines which fields are populated.
          example: bank_account
        currency:
          type: string
          description: >-
            Currency code this destination accepts (e.g., 'NGN', 'USD',
            'USDT_TRC20'). Payouts to this destination must use this currency.
          example: NGN
        status:
          type: string
          enum:
            - pending_review
            - approved
            - rejected
          description: >-
            Review status. `pending_review`: awaiting review, not usable yet.
            `approved`: cleared for payouts. `rejected`: permanently unusable,
            register a new destination instead.
          example: approved
        status_reason:
          type: string
          nullable: true
          description: >-
            Free-text reason set by review, populated when the destination is
            rejected. Null while pending or approved.
          example: null
        is_usable:
          type: boolean
          description: >-
            Whether this destination can be used for a payout right now. True
            only when `status` is `approved` and the destination has not been
            deactivated.
          example: true
        is_default:
          type: boolean
          description: >-
            Whether a payout schedule pays out to this destination for its
            currency. Set it with `PATCH
            /v1/payouts/destinations/{destination_id}`.
          example: false
        account_number:
          type: string
          nullable: true
          description: >-
            Account number for bank routes that use one. EUR SEPA uses iban; CAD
            Interac to email uses interac_email.
          example: '0123456789'
        account_name:
          type: string
          nullable: true
          description: >-
            Account holder name as resolved from the bank. Only populated for
            bank_account destinations.
          example: JOHN DOE
        bank_code:
          type: string
          nullable: true
          description: >-
            Supported local bank code from List Banks for the destination
            country. International schemes use their currency-specific routing
            fields.
          example: '058'
        bank_name:
          type: string
          nullable: true
          description: Full name of the bank. Only populated for bank_account destinations.
          example: Guaranty Trust Bank
        phone_number:
          type: string
          nullable: true
          description: >-
            Phone number associated with the mobile money account. Only
            populated for mobile_money destinations.
          example: null
        mobile_provider:
          type: string
          nullable: true
          description: >-
            Mobile money provider (e.g., 'MTN', 'Vodafone'). Only populated for
            mobile_money destinations.
          example: null
        wallet_address:
          type: string
          nullable: true
          description: >-
            Cryptocurrency wallet address. Only populated for crypto_wallet
            destinations.
          example: null
        network:
          type: string
          nullable: true
          description: >-
            Blockchain network (e.g., 'TRC20', 'ERC20'). Only populated for
            crypto_wallet destinations. May be included in currency code (e.g.,
            'USDT_TRC20').
          example: null
        reviewed_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            ISO 8601 timestamp when this destination was last reviewed by an
            admin. Null until reviewed.
          example: null
        created_at:
          type: string
          format: date-time
          nullable: true
          description: ISO 8601 timestamp when this destination was created.
          example: '2026-01-24T14:30:00.000Z'
        updated_at:
          type: string
          format: date-time
          nullable: true
          description: ISO 8601 timestamp when this destination was last updated.
          example: '2026-01-24T14:30:00.000Z'
        sort_code:
          type: string
          nullable: true
          maxLength: 12
          description: GBP sort code, six digits; spaces and dashes are normalized.
        iban:
          type: string
          nullable: true
          maxLength: 50
          description: IBAN for a EUR SEPA bank destination.
        swift_bic:
          type: string
          nullable: true
          maxLength: 20
          description: >-
            Bank BIC, 8 or 11 characters, for EUR SEPA. This does not select
            SWIFT; SWIFT payouts are not currently offered.
        routing_number:
          type: string
          nullable: true
          maxLength: 15
          description: Nine-digit US ABA routing number for USD ACH, Wire or RTP.
        bank_address:
          $ref: '#/components/schemas/PayoutBankAddress'
          nullable: true
          description: >-
            US bank branch address required for USD bank destinations. This is
            separate from the account holder address.
        institution_number:
          type: string
          nullable: true
          maxLength: 8
          description: >-
            Three-digit Canadian institution number for EFT or Interac to a bank
            account.
        transit_number:
          type: string
          nullable: true
          maxLength: 10
          description: >-
            Five-digit Canadian transit number for EFT or Interac to a bank
            account.
        interac_email:
          type: string
          nullable: true
          maxLength: 255
          description: Destination email for CAD Interac using interac_email.
        scheme:
          type: string
          nullable: true
          description: >-
            Choose ach, wire or rtp for USD; eft, interac_account or
            interac_email for CAD. Leave out for GBP and EUR. SWIFT payouts are
            not currently offered.
    PayoutBankAddress:
      type: object
      description: Address of the US bank branch. Required fields depend on the bank route.
      properties:
        line1:
          type: string
          nullable: true
          maxLength: 255
          description: Street address of the bank branch.
        city:
          type: string
          nullable: true
          maxLength: 100
          description: City of the bank branch.
        state:
          type: string
          nullable: true
          maxLength: 100
          description: State of the bank branch.
        postal_code:
          type: string
          nullable: true
          maxLength: 20
          description: Postal code of the bank branch.
        country:
          type: string
          nullable: true
          maxLength: 2
          description: Country code; USD bank routes require US.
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