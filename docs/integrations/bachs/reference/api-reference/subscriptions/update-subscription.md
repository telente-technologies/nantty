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

# Update a subscription

> Change a subscription. Send exactly one intent: change the plan, move a trial, or change the payment method. Returns the full updated subscription.



## OpenAPI

````yaml /docs/openapi/openapi.json patch /v1/subscriptions/{subscription_id}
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
  /v1/subscriptions/{subscription_id}:
    patch:
      tags:
        - Subscriptions
      summary: Update a subscription
      description: >-
        Change a subscription. Send exactly one intent: change the plan, move a
        trial, or change the payment method. Returns the full updated
        subscription.
      operationId: updateSubscription
      parameters:
        - name: subscription_id
          in: path
          required: true
          schema:
            type: string
          description: The subscription's public ID (sub_...).
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UpdateSubscriptionRequest'
            examples:
              Change the plan:
                value:
                  product_id: prod_premium
                  proration_behavior: invoice_now
              Change the seat count:
                value:
                  seats: 5
                  proration_behavior: invoice_now
              Add or extend a trial:
                value:
                  trial_end: '2026-08-10T12:00:00Z'
              End the trial now:
                value:
                  trial_end: '2026-07-13T12:00:00Z'
              Update the payment method:
                value:
                  payment_method_id: pm_new456
      responses:
        '200':
          description: The updated subscription
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/SubscriptionResponse'
              example:
                id: sub_1a2b3c4d5e6f
                payment_method_id: pm_7h8i9j0k
                status: active
                collection_method: charge_automatically
                currency: USD
                amount: '10.00'
                billing_cycle:
                  interval: month
                  frequency: 1
                quantity: 1
                seats: 1
                current_period_start: '2026-07-13T12:00:00Z'
                current_period_end: '2026-08-13T12:00:00Z'
                previously_billed_at: '2026-07-13T12:00:00Z'
                next_billed_at: '2026-08-13T12:00:00Z'
                trial_end: null
                cancel_at_period_end: false
                canceled_at: null
                created_at: '2026-07-13T12:00:00Z'
                product:
                  id: prod_abc123
                  name: Pro plan
                  description: Everything in Pro.
                  status: active
                  billing_cycle:
                    interval: month
                    frequency: 1
                  trial_period: null
                  created_at: '2026-07-01T09:00:00Z'
                  updated_at: '2026-07-01T09:00:00Z'
                items:
                  - id: si_11aa22bb
                    status: active
                    quantity: 1
                    seats: 1
                    recurring: true
                    price_type: fixed
                    unit_amount: '10.00'
                    currency: USD
                    previously_billed_at: '2026-07-13T12:00:00Z'
                    next_billed_at: '2026-08-13T12:00:00Z'
                    price:
                      id: price_pro_usd
                      product_id: prod_abc123
                      price_type: fixed
                      currency: USD
                      unit_amount: '10.00'
                      billing_cycle:
                        interval: month
                        frequency: 1
                      trial_period: null
                      seat_tiers: null
                      is_archived: false
                      created_at: '2026-07-01T09:00:00Z'
                      updated_at: '2026-07-01T09:00:00Z'
                    product:
                      id: prod_abc123
                      name: Pro plan
                      status: active
                      billing_cycle:
                        interval: month
                        frequency: 1
                      trial_period: null
                      created_at: '2026-07-01T09:00:00Z'
                      updated_at: '2026-07-01T09:00:00Z'
                    created_at: '2026-07-13T12:00:00Z'
                    updated_at: '2026-07-13T12:00:00Z'
                customer:
                  customer_id: cust_xyz789
                  email: customer@example.com
                  name: Jane Doe
                  phone_number: '+2348012345678'
                  metadata: {}
                  created_at: '2026-07-01T09:00:00Z'
                  updated_at: '2026-07-01T09:00:00Z'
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
        - ApiKeyAuth: []
components:
  schemas:
    UpdateSubscriptionRequest:
      type: object
      description: >-
        A single change to a subscription. Send exactly one intent per request:
        change the plan (product_id), change the seat count (seats), move a
        trial (trial_end), change the payment method (payment_method_id), or
        update metadata (metadata). Combining intents returns 400.
      properties:
        product_id:
          type: string
          maxLength: 64
          description: >-
            Move the subscription to this product (plan). The price is resolved
            from the product for the subscription's currency.
          example: prod_xyz456
        seats:
          type: integer
          minimum: 1
          description: >-
            The new total number of seats, not the number to add. Send `5` to go
            from 3 seats to 5. Adding seats charges the prorated difference for
            the rest of the period, settled the way `proration_behavior` says.
            Every renewal after that bills the new count. Removing seats gives
            the customer a prorated credit, whatever `proration_behavior` you
            send.
          example: 5
        subscription_item_id:
          type: string
          maxLength: 64
          description: >-
            The item to change, as `si_…`. Needed only when the subscription has
            more than one priced item. With one, Bachs changes that item.
          example: si_11aa22bb
        trial_end:
          type: string
          format: date-time
          description: Future = add/extend the trial; past-or-now = end it and bill now.
          example: '2026-05-01T00:00:00Z'
        payment_method_id:
          type: string
          maxLength: 64
          description: >-
            Point the subscription at a different saved card. If
            past_due/unpaid, retries immediately. Stands alone.
          example: pm_9f8e7d6c5b
        metadata:
          description: >-
            Merge key-value metadata into the subscription (up to 20 keys
            total). Sent keys are added or overwritten; a key sent with an
            empty-string value is removed; send an empty string (`""`) to clear
            all metadata. Stands alone: it cannot be combined with a plan,
            trial, or payment-method change.
          oneOf:
            - type: object
              maxProperties: 20
            - type: string
              enum:
                - ''
          example:
            plan: pro
            seat_count: '5'
        proration_behavior:
          type: string
          enum:
            - invoice_now
            - next_cycle
            - none
          description: >-
            How a plan or seat change is settled. `invoice_now`: the difference
            is charged straight away on a new invoice, and this is the default
            when you omit the field. `next_cycle`: the difference is added to
            the next renewal invoice. `none`: the change applies with nothing
            charged or credited. A change that lowers the price always becomes a
            credit, whatever you send.
          example: invoice_now
    SubscriptionResponse:
      type: object
      properties:
        id:
          type: string
          example: sub_1a2b3c4d5e6f
          description: Unique identifier for the subscription.
        customer:
          $ref: '#/components/schemas/Customer'
          description: >-
            The customer billed on each renewal, expanded inline so you can show
            who is being charged without a second call.
        payment_method_id:
          type: string
          nullable: true
          example: pm_7h8i9j0k
          description: >-
            The saved payment method billed on each renewal. `null` until a
            payment method is attached.
        status:
          type: string
          enum:
            - trialing
            - active
            - past_due
            - unpaid
            - canceled
            - paused
          description: >-
            Status of the subscription. Set automatically by Bachs as payments
            succeed or fail. `trialing`: In a free trial. No payment has been
            collected yet. `trial_end` marks when billing begins. `active`:
            Active and paid. Bachs is billing this subscription automatically
            each cycle. `past_due`: A cycle payment failed. Bachs is retrying
            the payment while access continues. `unpaid`: Payment retries have
            been exhausted. Access should be restricted. `canceled`: Canceled
            and will not renew. This is a terminal state. `paused`: Temporarily
            suspended. Billing is halted until the subscription resumes.
          example: active
        collection_method:
          type: string
          example: charge_automatically
          description: >-
            How renewals are collected. `charge_automatically` bills the saved
            card each cycle.
        currency:
          type: string
          example: USD
          description: >-
            The currency the subscription is billed in, as an ISO 4217 code.
            Subscriptions are USD only today.
        amount:
          type: string
          description: Recurring amount as a decimal string
          example: '10.00'
        billing_cycle:
          $ref: '#/components/schemas/SubscriptionCadence'
          description: >-
            How often the subscription renews, as an interval unit and a
            frequency, for example `month` with a frequency of `1` for monthly
            billing.
        quantity:
          type: integer
          description: Total billable quantity across the subscription's line items.
          example: 1
        seats:
          type: integer
          nullable: true
          description: >-
            The seat count that `seats` on Update Subscription changes. `null`
            when the subscription has more than one priced item. Read each
            item's `seats` then.
          example: 1
        current_period_start:
          type: string
          format: date-time
          description: Start of the period currently being billed for, in UTC.
          example: '2026-04-01T00:00:00Z'
        current_period_end:
          type: string
          format: date-time
          description: >-
            End of the period currently being billed for, in UTC. The next
            charge lands at this time unless the subscription is canceled first.
          example: '2026-05-01T00:00:00Z'
        previously_billed_at:
          type: string
          format: date-time
          nullable: true
          description: Start of the period that was last billed
          example: '2026-04-01T00:00:00Z'
        next_billed_at:
          type: string
          format: date-time
          nullable: true
          description: Next scheduled charge date
          example: '2026-05-01T00:00:00Z'
        trial_end:
          type: string
          format: date-time
          nullable: true
          description: >-
            When the free trial ends and billing begins, in UTC. `null` if the
            subscription is not trialing.
          example: '2026-04-15T00:00:00Z'
        cancel_at_period_end:
          type: boolean
          description: >-
            When `true`, the subscription stays active until
            `current_period_end` and is not renewed. When `false`, it renews
            normally.
          example: false
        canceled_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            When the subscription was canceled, in UTC. `null` if it has not
            been canceled.
          example: null
        created_at:
          type: string
          format: date-time
          description: When the subscription was created, in UTC.
          example: '2026-03-01T12:00:00Z'
        product:
          allOf:
            - $ref: '#/components/schemas/SubscriptionCatalogProduct'
          nullable: true
          description: >-
            The catalog product this subscription bills for, or `null` when the
            subscription is not tied to a single product.
        items:
          type: array
          items:
            $ref: '#/components/schemas/SubscriptionItem'
          description: >-
            The line items that make up the subscription. Each item ties a
            product and its price to a billed quantity.
        metadata:
          type: object
          description: >-
            Your own key-value data attached to the subscription at creation,
            returned unchanged.
          example:
            plan: pro
            seat_count: '5'
    Customer:
      type: object
      properties:
        customer_id:
          type: string
          example: cust_xyz789
          description: Unique identifier for the customer, prefixed with `cust_`.
        email:
          type: string
          nullable: true
          description: The customer's email address.
          example: jane@example.com
        name:
          type: string
          nullable: true
          example: Jane Doe
          description: The customer's full name. `null` when not set.
        phone_number:
          type: string
          nullable: true
          description: The customer's phone number in E.164 format, e.g. `+2348012345678`.
          example: '+2348012345678'
        metadata:
          type: object
          description: Your own key-value data attached to the customer.
          example:
            plan: pro
        created_at:
          type: string
          format: date-time
          nullable: true
          description: ISO 8601 timestamp when the customer was created.
          example: '2026-01-24T12:00:00.000Z'
        updated_at:
          type: string
          format: date-time
          nullable: true
          description: ISO 8601 timestamp when the customer was last updated.
          example: '2026-01-24T12:00:00.000Z'
        billing_address:
          allOf:
            - $ref: '#/components/schemas/CustomerBillingAddress'
          nullable: true
          description: The customer's billing address, or `null` if none is set.
    SubscriptionCadence:
      type: object
      properties:
        interval:
          type: string
          enum:
            - day
            - week
            - month
            - year
          description: >-
            Unit of time for each billing cycle. `day`: billed daily. `week`:
            billed weekly. `month`: billed monthly. `year`: billed yearly.
          example: month
        frequency:
          type: integer
          description: >-
            Number of intervals per cycle. For example, `interval` `month` with
            `frequency` `3` bills every three months.
          example: 1
    SubscriptionCatalogProduct:
      type: object
      properties:
        id:
          type: string
          example: prod_abc123
          description: Unique identifier for the product.
        name:
          type: string
          description: The product's name, shown to customers at checkout.
          example: Pro plan
        description:
          type: string
          nullable: true
          description: The product's description. `null` if none was set.
          example: Everything in Basic, plus priority support.
        status:
          type: string
          description: Whether the product is active or archived.
          example: active
        billing_cycle:
          allOf:
            - $ref: '#/components/schemas/SubscriptionCadence'
          nullable: true
        trial_period:
          allOf:
            - $ref: '#/components/schemas/TrialPeriod'
          nullable: true
        created_at:
          type: string
          format: date-time
          description: When the product was created, in UTC.
          example: '2026-03-01T12:00:00Z'
        updated_at:
          type: string
          format: date-time
          description: When the product was last updated, in UTC.
          example: '2026-03-01T12:00:00Z'
    SubscriptionItem:
      type: object
      properties:
        id:
          type: string
          example: si_11aa22bb
          description: Unique identifier for the line item.
        status:
          type: string
          description: >-
            Lifecycle status of the item. Follows the parent subscription's
            status.
          example: active
        quantity:
          type: integer
          description: The billed quantity for this item.
          example: 1
        seats:
          type: integer
          description: >-
            The seat count for this item. The same number as `quantity`, and the
            value `seats` on Update Subscription sets.
          example: 1
        recurring:
          type: boolean
          description: >-
            Whether this item recurs each billing cycle. Always `true` for
            subscription items.
          example: true
        price_type:
          type: string
          enum:
            - fixed
            - free
            - custom
          description: >-
            How this line item is priced. `fixed`: a set price per cycle, the
            same for every customer. `free`: no charge. `custom`: the customer
            chose the amount at checkout, within the product's bounds.
          example: fixed
        unit_amount:
          type: string
          description: >-
            Price for one unit of this item, as a decimal string in the item's
            currency.
          example: '10.00'
        currency:
          type: string
          description: The currency this item is billed in, as an ISO 4217 code.
          example: USD
        previously_billed_at:
          type: string
          format: date-time
          nullable: true
          description: >-
            When this item was last billed, in UTC. `null` if it has not been
            billed yet.
          example: '2026-04-01T00:00:00Z'
        next_billed_at:
          type: string
          format: date-time
          nullable: true
          description: When this item will next be billed, in UTC.
          example: '2026-05-01T00:00:00Z'
        price:
          allOf:
            - $ref: '#/components/schemas/SubscriptionItemPrice'
          nullable: true
        product:
          allOf:
            - $ref: '#/components/schemas/SubscriptionCatalogProduct'
          nullable: true
        created_at:
          type: string
          format: date-time
          description: When the item was created, in UTC.
          example: '2026-03-01T12:00:00Z'
        updated_at:
          type: string
          format: date-time
          description: When the item was last updated, in UTC.
          example: '2026-04-01T00:00:00Z'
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
    CustomerBillingAddress:
      type: object
      description: >-
        A customer's billing address. Treated as one atomic value: on update, a
        supplied object replaces every component rather than merging with what's
        stored.
      properties:
        line1:
          type: string
          nullable: true
          maxLength: 255
          example: 40 Yaba Road
          description: Street address. Required whenever an address is supplied.
        line2:
          type: string
          nullable: true
          maxLength: 255
          example: null
          description: Apartment, suite, unit, etc. `null` when not set.
        city:
          type: string
          nullable: true
          maxLength: 128
          example: Lagos
          description: City, district, or suburb.
        state:
          type: string
          nullable: true
          maxLength: 128
          example: Lagos
          description: State, province, or region.
        postal_code:
          type: string
          nullable: true
          maxLength: 32
          example: '101245'
          description: ZIP or postal code.
        country:
          type: string
          nullable: true
          minLength: 2
          maxLength: 2
          example: NG
          description: >-
            Two-letter ISO-3166-1 alpha-2 country code. Required whenever an
            address is supplied.
    TrialPeriod:
      type: object
      description: >-
        The length of the free trial before the first charge, expressed as a
        count of time units. For example, `{ "interval": "day", "frequency": 14
        }` is a 14-day trial.
      properties:
        interval:
          type: string
          enum:
            - day
            - week
            - month
            - year
          description: >-
            The unit of time the trial is measured in: `day`, `week`, `month`,
            or `year`.
          example: day
        frequency:
          type: integer
          description: >-
            How many `interval` units the trial lasts. For example, `interval`
            `day` with `frequency` `14` is a 14-day trial.
          example: 14
      required:
        - interval
        - frequency
    SubscriptionItemPrice:
      type: object
      properties:
        id:
          type: string
          example: price_pro_usd
          description: Unique identifier for the price.
        product_id:
          type: string
          description: The product this price belongs to.
          example: prod_abc123
        price_type:
          type: string
          enum:
            - fixed
            - free
            - custom
          description: >-
            How this line item is priced. `fixed`: a set price per cycle, the
            same for every customer. `free`: no charge. `custom`: the customer
            chose the amount at checkout, within the product's bounds.
          example: fixed
        currency:
          type: string
          description: The currency of this price, as an ISO 4217 code.
          example: USD
        unit_amount:
          type: string
          description: Decimal string at the currency's precision
          example: '10.00'
        billing_cycle:
          allOf:
            - $ref: '#/components/schemas/SubscriptionCadence'
          nullable: true
        trial_period:
          allOf:
            - $ref: '#/components/schemas/TrialPeriod'
          nullable: true
        seat_tiers:
          type: object
          nullable: true
          description: >-
            Reserved for seat-based pricing. `null` for the standard pricing
            available today.
          example: null
        is_archived:
          type: boolean
          description: >-
            Whether the price has been archived. Archived prices keep billing
            existing subscribers but are not offered for new checkouts.
          example: false
        created_at:
          type: string
          format: date-time
          description: When the price was created, in UTC.
          example: '2026-03-01T12:00:00Z'
        updated_at:
          type: string
          format: date-time
          description: When the price was last updated, in UTC.
          example: '2026-03-01T12:00:00Z'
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