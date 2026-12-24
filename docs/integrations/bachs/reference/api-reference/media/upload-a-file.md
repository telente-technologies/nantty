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

# Upload a file

> Upload a product image and receive an `upload_id`. Pass this ID in the `media` array when creating or updating a product.

Files must be sent as `multipart/form-data`. Maximum size is **20 MB**.

This endpoint is for product media. For a person's identity document or a company filing, use [Upload a compliance file](/api-reference/files/upload-a-compliance-file) instead. It checks the file type and records what the file is for.



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/utilities/uploads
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
  /v1/utilities/uploads:
    post:
      tags:
        - Media
      summary: Upload a file
      description: >-
        Upload a product image and receive an `upload_id`. Pass this ID in the
        `media` array when creating or updating a product.


        Files must be sent as `multipart/form-data`. Maximum size is **20 MB**.


        This endpoint is for product media. For a person's identity document or
        a company filing, use [Upload a compliance
        file](/api-reference/files/upload-a-compliance-file) instead. It checks
        the file type and records what the file is for.
      operationId: createUpload
      parameters:
        - name: X-Account-Id
          in: header
          required: false
          schema:
            type: string
          description: >-
            The connected account the file is for. Without it the file is stored
            under your own platform account.
          example: acct_3Wq8ZfT1yHnJ5sVe
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              required:
                - file
              properties:
                file:
                  type: string
                  format: binary
                  description: The file to upload. Maximum 20 MB.
                scope:
                  type: string
                  default: general
                  pattern: ^[a-z0-9_-]{1,64}$
                  description: >-
                    Logical grouping for the upload. Use `product-media` for
                    product images. Defaults to `general`.
      responses:
        '201':
          description: Upload created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UploadResponse'
              example:
                upload_id: upl_4f3e2d1c
                file_name: product-hero.png
                mime_type: image/png
                file_size_bytes: 204800
                url: https://cdn.bachs.io/uploads/upl_4f3e2d1c/product-hero.png
                linked_resource_type: null
                linked_resource_id: null
                created_at: '2026-01-24T12:00:00.000Z'
                updated_at: '2026-01-24T12:00:00.000Z'
        '400':
          $ref: '#/components/responses/ValidationError'
        '401':
          $ref: '#/components/responses/Unauthorized'
components:
  schemas:
    UploadResponse:
      type: object
      description: A stored file and its metadata.
      properties:
        upload_id:
          type: string
          description: >-
            Unique identifier for this upload. Pass it wherever an endpoint
            accepts a file reference.
          example: upl_4f3e2d1c
        file_name:
          type: string
          description: The file name you uploaded, preserved unchanged.
          example: product-hero.png
        mime_type:
          type: string
          description: >-
            The media type detected from the file's contents, which may differ
            from what its extension suggests.
          example: image/png
        file_size_bytes:
          type: integer
          description: Size of the stored file in bytes.
          example: 204800
        url:
          type: string
          nullable: true
          description: >-
            URL the file can be fetched from. `null` for a private upload, which
            is served only through the API.
          example: https://cdn.bachs.io/uploads/upl_4f3e2d1c/product-hero.png
        linked_resource_type:
          type: string
          nullable: true
          description: >-
            The kind of resource this upload is attached to, for example
            `product`. `null` while the upload is unattached.
          example: product
        linked_resource_id:
          type: string
          nullable: true
          description: >-
            ID of the resource this upload is attached to. `null` while the
            upload is unattached.
          example: prod_abc123
        created_at:
          type: string
          format: date-time
          description: ISO 8601 timestamp of when the file was uploaded.
          example: '2026-02-22T12:00:00.000Z'
        updated_at:
          type: string
          format: date-time
          description: >-
            ISO 8601 timestamp of when the upload was last changed, which
            includes being attached to a resource.
          example: '2026-02-22T12:01:30.000Z'
      required:
        - upload_id
        - file_name
        - mime_type
        - file_size_bytes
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