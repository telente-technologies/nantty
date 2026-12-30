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

# Add a person

> Add a person to the account. Roles are flags, so one person can be representative, owner and director at once.



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/accounts/{account_id}/persons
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
  /v1/accounts/{account_id}/persons:
    post:
      tags:
        - Persons
      summary: Add a person
      description: >-
        Add a person to the account. Roles are flags, so one person can be
        representative, owner and director at once.
      operationId: createConnectedAccountPerson
      parameters:
        - name: account_id
          in: path
          required: true
          schema:
            type: string
          description: >-
            The account to act on. It must be one of your own accounts; any
            other ID returns `404`.
          example: acct_3Wq8ZfT1yHnJ5sVe
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/PersonWriteRequest'
            example:
              first_name: Ada
              last_name: Obi
              dob: '1990-04-12'
              address:
                line1: 14 Balogun Street
                city: Lagos
                state: Lagos
                postal_code: '101241'
                country: NG
              phone: '+2348012345678'
              email: ada@example.com
              relationship:
                representative: true
                owner: true
                director: false
      responses:
        '201':
          description: The person that was added.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PersonResponse'
              example:
                id: per_3a91c0d7
                first_name: Ada
                last_name: Obi
                dob: '1990-04-12'
                address:
                  line1: 14 Balogun Street
                  city: Lagos
                  state: Lagos
                  postal_code: '101241'
                  country: NG
                phone: '+2348012345678'
                email: ada@example.com
                relationship:
                  representative: true
                  owner: true
                  director: false
                verification:
                  status: unverified
                  document_provided: false
                  failure_reason: null
                created_at: '2026-08-10T09:31:12.000Z'
                updated_at: '2026-08-10T09:31:12.000Z'
                bvn_provided: true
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
      security:
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    PersonWriteRequest:
      type: object
      description: >-
        What you can say about one person. A key we do not know is refused (`400
        VALIDATION_ERROR`), including the old `id_number`, `id_numbers`,
        `id_type` and `country`.
      properties:
        first_name:
          type: string
          description: >-
            The person's given name as it appears on their government ID, since
            a mismatch against the document is the most common reason identity
            verification is rejected. On an update, omitting this key leaves the
            stored value alone and sending it as `null` clears it.
          example: Ada
        last_name:
          type: string
          description: >-
            The person's family name as it appears on their government ID,
            checked against the document alongside `first_name`. On an update,
            omitting this key leaves the stored value alone and sending it as
            `null` clears it.
          example: Obi
        dob:
          type: string
          description: ISO-8601 date, `YYYY-MM-DD`.
        address:
          type: object
          additionalProperties: true
          description: >-
            The person's residential address, as an object with `line1`, `city`,
            `state` and `country` (two-letter ISO 3166-1), plus an optional
            `postal_code`. It is written whole rather than merged, so send every
            key you want kept; on an update, omitting this key leaves the stored
            address alone and sending it as `null` clears it.
        phone:
          type: string
          description: >-
            A contact number for this person, kept with their identity record
            and passed on when their identity is checked, 32 characters or
            fewer. On an update, omitting this key leaves the stored value alone
            and sending it as `null` clears it.
          example: '+2348012345678'
        email:
          type: string
          format: email
          description: >-
            This person's own email address, separate from the account's
            `contact_email`, and used for correspondence about their
            verification rather than the account's. It must be a valid address
            or the request fails with `422`, and it must be the person's own: an
            alias with a `+`, your own email or a teammate's, or any address on
            your company domain is refused with `400 email_not_persons_own`; on
            an update, omitting this key leaves the stored value alone and
            sending it as `null` clears it.
          example: ada@example.com
        nationality:
          type: string
          description: Two-letter ISO country code.
          example: NG
        bvn:
          type: string
          description: >-
            The person's Bank Verification Number, for a Nigerian person. Never
            sent back: read `bvn_provided`. ID numbers and ID photos are not
            taken here: the person proves who they are on their own identity
            link.
          example: '22222222222'
        relationship:
          $ref: '#/components/schemas/PersonRelationship'
      additionalProperties: false
    PersonResponse:
      type: object
      properties:
        id:
          type: string
          example: per_3a91c0d7
          description: >-
            The person's identifier, prefixed `per_`. Requirement keys are
            anchored to it, so `persons.per_3a91c0d7.id_document` names exactly
            who owes a document.
        first_name:
          type: string
          nullable: true
          description: >-
            The person's given name as recorded, or `null` when it has not been
            supplied yet. It is the name their identity document is checked
            against.
          example: Ada
        last_name:
          type: string
          nullable: true
          description: >-
            The person's family name as recorded, or `null` when it has not been
            supplied yet. It is checked against the identity document alongside
            `first_name`.
          example: Obi
        dob:
          type: string
          nullable: true
          description: ISO-8601 date, `YYYY-MM-DD`.
          example: '1990-04-12'
        address:
          type: object
          additionalProperties: true
          nullable: true
          description: >-
            The person's residential address, carrying the `line1`, `city`,
            `state`, `postal_code` and `country` keys that were written, or
            `null` when no address has been supplied. It is stored whole, so a
            later write replaces it rather than merging into it.
        phone:
          type: string
          nullable: true
          description: >-
            The contact number recorded for this person, returned exactly as it
            was sent, or `null` when none has been supplied.
          example: '+2348012345678'
        email:
          type: string
          nullable: true
          description: >-
            The email address recorded for this person, or `null` when none has
            been supplied. It belongs to the person, not to the account, so it
            differs from the account's `contact_email`.
          example: ada@example.com
        nationality:
          type: string
          nullable: true
          example: NG
        bvn_provided:
          type: boolean
          description: Whether a BVN is on file. The number itself is never sent back.
          example: true
        relationship:
          $ref: '#/components/schemas/PersonRelationship'
        verification:
          $ref: '#/components/schemas/PersonVerification'
        created_at:
          type: string
          format: date-time
          description: When the person was added to the account, ISO 8601 in UTC.
          example: '2026-08-10T09:31:12.000Z'
        updated_at:
          type: string
          format: date-time
          description: >-
            When the person record last changed, ISO 8601 in UTC. A verification
            outcome we record moves it as well as your own writes, so do not
            read it as the time of your last edit.
          example: '2026-08-11T14:05:40.219Z'
    PersonRelationship:
      type: object
      description: >-
        Roles as flags. One person can be representative, owner and director at
        once.
      properties:
        representative:
          type: boolean
          description: The person who controls the account and acts for it.
        owner:
          type: boolean
          description: A beneficial owner at or above the ownership threshold.
        director:
          type: boolean
          description: >-
            `true` when the person sits on the board of the company behind the
            account. It is independent of the other flags, so setting it does
            not clear `representative`, `owner` or `executive`.
          example: false
    PersonVerification:
      type: object
      description: >-
        What has been established about this person. How it was established is
        not reported.
      properties:
        status:
          type: string
          enum:
            - unverified
            - pending
            - verified
            - failed
            - not_required
          description: >-
            unverified: no decision yet. pending: a check is running. verified
            or failed: the decision. not_required: nothing the account asked for
            needs this person's identity checked, so no decision will be made.
        document_provided:
          type: boolean
          description: Whether an identity document is held.
        failure_reason:
          type: string
          nullable: true
          description: Written for display to the account holder.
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