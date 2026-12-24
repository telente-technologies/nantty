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

# Answer a request for information

> Answer one question of the request, or several at once. Each answer is final: a question already answered, or one in a closed request, is refused. Upload each file first with `POST /v1/files` and the `X-Account-Id` header set to the account, then send its ID; a file that is not the account's own is refused, so one account's files never reach another's answer. Once every open question is answered, the request moves to `waiting_on_us`. Answers are saved one at a time, so when one is refused, the answers before it may already be saved: list the requests again before you retry. Returns the request. Requires `connected_accounts:write`. See [Requests for information](/connect/reference/fields#requests-for-information).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/accounts/{account_id}/rfis/{rfi_id}/answers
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
  /v1/accounts/{account_id}/rfis/{rfi_id}/answers:
    post:
      tags:
        - Requests for information
      summary: Answer a request for information
      description: >-
        Answer one question of the request, or several at once. Each answer is
        final: a question already answered, or one in a closed request, is
        refused. Upload each file first with `POST /v1/files` and the
        `X-Account-Id` header set to the account, then send its ID; a file that
        is not the account's own is refused, so one account's files never reach
        another's answer. Once every open question is answered, the request
        moves to `waiting_on_us`. Answers are saved one at a time, so when one
        is refused, the answers before it may already be saved: list the
        requests again before you retry. Returns the request. Requires
        `connected_accounts:write`. See [Requests for
        information](/connect/reference/fields#requests-for-information).
      operationId: answerConnectedAccountRfi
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
        - name: rfi_id
          in: path
          required: true
          schema:
            type: string
          description: The request to answer, prefixed `rfi_`.
          example: rfi_4Tz8kQ2mWc7Xp1Lb
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RfiAnswersRequest'
            example:
              answers:
                - question_id: qst_2Wd7pK4nRx9Lc5Ty
                  text: A one-year design course, delivered online.
                  file_ids:
                    - upl_6Hc2nV8qLw3RtZ5y
      responses:
        '200':
          description: The request, with the answers saved.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Rfi'
              example:
                id: rfi_4Tz8kQ2mWc7Xp1Lb
                kind: transaction
                charge_id: ch_8Lq3vN6tXw2Rp9Kd
                reason: We review some payments to keep the account safe.
                optional: null
                deadline: null
                state: waiting_on_us
                created_at: '2026-12-08T10:14:02Z'
                closed_at: null
                questions:
                  - id: qst_2Wd7pK4nRx9Lc5Ty
                    content: What did the customer buy in this payment?
                    reason: null
                    accepts: both
                    status: answered
                    answer:
                      text: A one-year design course, delivered online.
                      files:
                        - id: upl_6Hc2nV8qLw3RtZ5y
                          name: invoice-1042.pdf
                    input: null
        '400':
          description: >-
            The question is already answered or its request is closed
            (`QUESTION_NOT_OPEN`), or the answer does not fit the question
            (`ANSWER_NOT_ACCEPTED`): text sent to a question that takes a
            document, no file for one that needs a file, a file that is not the
            account's own, or a `selfie` question. `detail` says what to fix.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              example:
                detail: This question needs a file.
                error_code: ANSWER_NOT_ACCEPTED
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
            The account is not one of yours (`NOT_FOUND`), the request is not on
            the account (`RFI_NOT_FOUND`), or a question is not in this request
            (`QUESTION_NOT_FOUND`).
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Error'
              example:
                detail: Request for information not found
                error_code: RFI_NOT_FOUND
        '422':
          $ref: '#/components/responses/ValidationError'
      security:
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    RfiAnswersRequest:
      type: object
      additionalProperties: false
      required:
        - answers
      properties:
        answers:
          type: array
          minItems: 1
          maxItems: 20
          items:
            $ref: '#/components/schemas/RfiAnswer'
          description: One answer or several, one per question. Each answer is final.
    Rfi:
      type: object
      description: >-
        A request for information: questions our team asks a business when it
        needs something that is not a requirement. Nothing is held while one is
        open.
      required:
        - id
        - kind
        - reason
        - state
        - created_at
        - questions
      properties:
        id:
          type: string
          description: The request's ID, prefixed `rfi_`.
          example: rfi_4Tz8kQ2mWc7Xp1Lb
        kind:
          type: string
          enum:
            - onboarding
            - transaction
          description: >-
            `onboarding`: about the business. `transaction`: about one payment,
            named in `charge_id`.
          example: transaction
        charge_id:
          type: string
          nullable: true
          description: The payment a `transaction` request is about. Null for `onboarding`.
          example: ch_8Lq3vN6tXw2Rp9Kd
        reason:
          type: string
          description: Why we are asking, in words you can show the business.
          example: We review some payments to keep the account safe.
        optional:
          type: string
          nullable: true
          description: >-
            Set when nothing waits on this request: the sentence that says so,
            such as `Optional. Everything else works without it.` Such a request
            is never shown as owed.
          example: null
        deadline:
          type: string
          format: date-time
          nullable: true
          description: Shown only. Nothing happens when it passes.
          example: null
        state:
          type: string
          enum:
            - waiting_on_merchant
            - waiting_on_us
            - closed
          description: >-
            `waiting_on_merchant`: at least one question is still `requested`.
            `waiting_on_us`: every open question is answered and our team reads
            the answers. `closed`: our team closed it, or every question closed.
            Asking more questions on a request sends it back to
            `waiting_on_merchant`.
          example: waiting_on_merchant
        created_at:
          type: string
          format: date-time
          description: When the request was opened.
          example: '2026-12-08T10:14:02Z'
        closed_at:
          type: string
          format: date-time
          nullable: true
          description: When the request closed. Null while it is open.
          example: null
        questions:
          type: array
          items:
            $ref: '#/components/schemas/RfiQuestion'
          description: The questions, in the order they were asked.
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
    RfiAnswer:
      type: object
      additionalProperties: false
      required:
        - question_id
      properties:
        question_id:
          type: string
          maxLength: 64
          description: The question to answer, prefixed `qst_`. It must be in this request.
          example: qst_2Wd7pK4nRx9Lc5Ty
        text:
          type: string
          maxLength: 4000
          nullable: true
          description: The written answer.
          example: A one-year design course, delivered online.
        file_ids:
          type: array
          maxItems: 10
          items:
            type: string
          description: >-
            Files for the answer, prefixed `upl_`. Upload each first with `POST
            /v1/files` and the `X-Account-Id` header set to the account: a file
            that is not the account's own is refused.
          example:
            - upl_6Hc2nV8qLw3RtZ5y
        fields:
          type: object
          nullable: true
          description: >-
            For a question with an `input`: an address by its parts (`line1`,
            `line2`, `city`, `state`, `postal_code`, `country`), an ID as
            `{document_type, front_file_id, back_file_id}`, `{value}` for a
            date, phone or choice, or a review as `{review:
            {business_description, business_fulfillment, business_remediation,
            additional_information, evidence_links, video_file_id},
            declaration_accepted}`.
    RfiQuestion:
      type: object
      description: One question in a request for information.
      required:
        - id
        - content
        - accepts
        - status
        - answer
      properties:
        id:
          type: string
          description: The question's ID, prefixed `qst_`.
          example: qst_2Wd7pK4nRx9Lc5Ty
        content:
          type: string
          description: The question itself.
          example: What did the customer buy in this payment?
        reason:
          type: string
          nullable: true
          description: Why we ask this one, when given.
          example: null
        accepts:
          type: string
          enum:
            - text
            - document
            - both
          description: >-
            What answers it. `text`: a written answer and no files. `document`:
            at least one file. `both`: text, files, or both.
          example: both
        status:
          type: string
          enum:
            - requested
            - answered
            - closed
          description: >-
            `requested`: waiting for an answer. `answered`: final; it cannot be
            answered again. `closed`: never answered and no longer asked.
          example: requested
        answer:
          $ref: '#/components/schemas/RfiQuestionAnswer'
        input:
          allOf:
            - $ref: '#/components/schemas/RfiQuestionInput'
          nullable: true
          description: >-
            Set when the question needs its own form. Null: plain text or a
            document, as `accepts` says.
    RfiQuestionAnswer:
      type: object
      description: What the business answered. Empty until the question is answered.
      properties:
        text:
          type: string
          nullable: true
          description: The written answer.
          example: A one-year design course, delivered online.
        files:
          type: array
          items:
            $ref: '#/components/schemas/RfiAnswerFile'
          description: The files given with the answer.
    RfiQuestionInput:
      type: object
      description: >-
        The form a question needs when plain text or a document will not do.
        Answer it with `fields`.
      required:
        - type
      properties:
        type:
          type: string
          enum:
            - text
            - date
            - phone
            - select
            - address
            - files
            - text_with_files
            - id_document
            - review
            - selfie
          description: >-
            The kind of answer the question takes. A `selfie` question cannot be
            answered through the API: sending an answer to one returns `400
            ANSWER_NOT_ACCEPTED`.
          example: id_document
        options:
          type: array
          nullable: true
          items:
            type: string
          description: >-
            The choices, for a `select` question, or the kinds of ID accepted,
            for an `id_document` question.
        needs:
          type: string
          nullable: true
          enum:
            - back_of
            - another_id
            - null
          description: >-
            For an `id_document` question: `back_of` asks only for the back of
            the one kind of ID in `options`; `another_id` asks for any kind in
            `options`, every page.
        fields:
          type: array
          nullable: true
          items:
            type: object
          description: >-
            For a `review` question: its boxes, each with `id`, `label`,
            `required` and `min_words`.
        max_files:
          type: integer
          nullable: true
          description: 'For a `review` question: the most files it takes.'
        max_links:
          type: integer
          nullable: true
          description: 'For a `review` question: the most links it takes.'
        video:
          type: object
          nullable: true
          description: >-
            For a `review` question: the recording it takes, with `required`,
            `min_seconds`, `max_seconds`, `max_mb` and `accepts` (content
            types). Sent as `fields.review.video_file_id`. With one, no box in
            `fields` needs an answer.
        suspension:
          type: object
          nullable: true
          description: >-
            For a `review` question: what the review is about, with
            `suspended_at`, `reason`, `balance` and `appeal_by`. Any of them may
            be null.
        receipts:
          type: array
          nullable: true
          items:
            type: object
          description: >-
            For a `review` question: recent sales the business may show were
            delivered, each with `id`, `customer` and `paid_at`. Answered as
            `fields.review.proofs`: a list of `{receipt_id, explanation,
            file_ids}`.
        declaration:
          type: string
          nullable: true
          description: >-
            For a `review` question: the words the business agrees to by sending
            it.
    RfiAnswerFile:
      type: object
      description: A file given in an answer.
      required:
        - id
      properties:
        id:
          type: string
          description: The upload's ID, prefixed `upl_`.
          example: upl_6Hc2nV8qLw3RtZ5y
        name:
          type: string
          nullable: true
          description: The file's name when it was uploaded.
          example: invoice-1042.pdf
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