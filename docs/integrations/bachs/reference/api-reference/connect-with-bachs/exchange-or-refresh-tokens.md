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

# Exchange or refresh tokens

> Swaps an approved code for scoped access to a business, or rotates the current refresh token. Authenticate with your app's client secret, as HTTP Basic or `client_secret` in the body. Apps moved from Connect with Bachs may use the owner's secret key with `connected_accounts:write` until their first call with a client secret. Each refresh moves the connection's end to 90 days from now. See [Connect a business](/apps/connect-a-business).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/connect/oauth/token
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
  /v1/connect/oauth/token:
    post:
      tags:
        - Connect with Bachs
      summary: Exchange or refresh tokens
      description: >-
        Swaps an approved code for scoped access to a business, or rotates the
        current refresh token. Authenticate with your app's client secret, as
        HTTP Basic or `client_secret` in the body. Apps moved from Connect with
        Bachs may use the owner's secret key with `connected_accounts:write`
        until their first call with a client secret. Each refresh moves the
        connection's end to 90 days from now. See [Connect a
        business](/apps/connect-a-business).
      operationId: exchangeConnectAppToken
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ConnectAppTokenRequest'
            example:
              grant_type: authorization_code
              client_id: app_9Kd2Mw7Qx1Lr5Tn8Vb3Hs6Pz
              redirect_uri: https://platform.example/bachs/callback
              code: dQ6Bt0y2QmJc_XO-x-zZS1POIRsOPdCmDueYpYBEvyI
              code_verifier: dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk
          application/x-www-form-urlencoded:
            schema:
              $ref: '#/components/schemas/ConnectAppTokenRequest'
            example:
              grant_type: refresh_token
              client_id: app_9Kd2Mw7Qx1Lr5Tn8Vb3Hs6Pz
              refresh_token: 9w42ebfsXyghxLDgN0ZM0h6tYYyjrW0nXUTvVLnup2g
      responses:
        '200':
          description: >-
            Scoped business credentials, or the legacy account reference. Tokens
            are never returned by the browser callback.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConnectAppTokenResponse'
              example:
                account_id: acct_8Qz4k2Bp6NvR7dHc
                livemode: false
                token_type: Bearer
                access_token: >-
                  sk_sandbox_9cfa0c7e_o7ozvw-rhGzcnD214SWK33C2C1s44Q4UA3kTmxRWcZs
                refresh_token: 9w42ebfsXyghxLDgN0ZM0h6tYYyjrW0nXUTvVLnup2g
                expires_in: 3600
                scope: payments:read
                webhook_endpoint_id: whe_7Qm2cN6vR4pK8dLs
                webhook_signing_secret: >-
                  whsec_68e0eec57fcfdba7aff2465787b23ceca5325257d72c5426aa735305ce193da3
        '400':
          description: >-
            An invalid, expired, revoked, or replayed OAuth credential, or an
            invalid request.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConnectAppOAuthError'
              example:
                error: invalid_grant
                error_description: The authorization code is not valid.
        '401':
          description: The client could not be authenticated.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConnectAppOAuthError'
              example:
                error: invalid_client
                error_description: The client could not be authenticated.
        '403':
          $ref: '#/components/responses/Forbidden'
        '429':
          $ref: '#/components/responses/TooManyRequests'
      security:
        - AppClientAuth: []
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    ConnectAppTokenRequest:
      type: object
      required:
        - grant_type
        - client_id
      properties:
        grant_type:
          type: string
          description: >-
            Use authorization_code to exchange a code, or refresh_token to
            rotate credentials.
          example: authorization_code
          enum:
            - authorization_code
            - refresh_token
        client_id:
          type: string
          description: >-
            The public ID of the app registered by the platform authenticating
            this request.
          example: cwb_Kb2tCV58C3AmqN7PKT4vS8YW
        code:
          type: string
          description: >-
            The single-use code from the callback; required for
            authorization_code.
          example: dQ6Bt0y2QmJc_XO-x-zZS1POIRsOPdCmDueYpYBEvyI
        code_verifier:
          type: string
          description: The original PKCE verifier; required for authorization_code.
          example: dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk
        redirect_uri:
          type: string
          description: >-
            The exact registered callback used to start authorization; required
            for authorization_code.
          example: https://platform.example/bachs/callback
        refresh_token:
          type: string
          description: The current refresh token; required for refresh_token.
          example: 9w42ebfsXyghxLDgN0ZM0h6tYYyjrW0nXUTvVLnup2g
        client_secret:
          type: string
          description: >-
            Your app's client secret, when you do not send it as HTTP Basic.
            Never send it from a browser.
    ConnectAppTokenResponse:
      type: object
      required:
        - account_id
        - livemode
      properties:
        account_id:
          type: string
          description: The existing business authorized by the merchant.
          example: acct_8Qz4k2Bp6NvR7dHc
        livemode:
          type: boolean
          description: When true, these credentials belong to the live environment.
          example: false
        token_type:
          type: string
          description: >-
            The authorization scheme used with the access token. Returned for
            app authorizations.
          example: Bearer
        access_token:
          type: string
          description: >-
            The approved business credential; send it in the Authorization
            header and store it only on your server.
          example: sk_sandbox_9cfa0c7e_o7ozvw-rhGzcnD214SWK33C2C1s44Q4UA3kTmxRWcZs
        refresh_token:
          type: string
          description: >-
            The rotating refresh credential; store each replacement atomically
            with its access token.
          example: 9w42ebfsXyghxLDgN0ZM0h6tYYyjrW0nXUTvVLnup2g
        expires_in:
          type: integer
          description: >-
            Seconds until the access token expires, normally 3600 and shorter
            near the connection expiry.
          example: 3600
        scope:
          type: string
          description: The approved permissions, separated by spaces.
          example: payments:read
        webhook_endpoint_id:
          type: string
          description: >-
            The automatic webhook subscription ID, returned only during code
            exchange when an endpoint is configured.
          example: whe_7Qm2cN6vR4pK8dLs
        webhook_signing_secret:
          type: string
          description: >-
            The webhook verification secret, returned only during code exchange
            when an endpoint is configured.
          example: >-
            whsec_68e0eec57fcfdba7aff2465787b23ceca5325257d72c5426aa735305ce193da3
    ConnectAppOAuthError:
      type: object
      required:
        - error
        - error_description
      properties:
        error:
          type: string
          description: The OAuth error code your server should handle.
          example: invalid_grant
        error_description:
          type: string
          description: Explains why the OAuth request was refused.
          example: The authorization code is not valid.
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
    AppClientAuth:
      type: http
      scheme: basic
      description: >-
        Your app's `client_id` as the username and its client secret
        (`appsk_live_...` or `appsk_test_...`) as the password. You can send
        `client_secret` in the body instead. See [Connect a
        business](/apps/connect-a-business).

````

This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.