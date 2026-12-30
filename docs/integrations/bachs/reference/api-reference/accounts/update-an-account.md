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

# Update an account

> The one write path for an account, yours or one you own. Set its contact details, ask for or withdraw capabilities, and send requirement values in one call. Omitted keys are left alone. Asking for a capability switches nothing on by itself: it adds the requirements the capability needs. See [Capabilities](/connect/capabilities).



## OpenAPI

````yaml /docs/openapi/openapi.json post /v1/accounts/{account_id}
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
  /v1/accounts/{account_id}:
    post:
      tags:
        - Accounts
      summary: Update an account
      description: >-
        The one write path for an account, yours or one you own. Set its contact
        details, ask for or withdraw capabilities, and send requirement values
        in one call. Omitted keys are left alone. Asking for a capability
        switches nothing on by itself: it adds the requirements the capability
        needs. See [Capabilities](/connect/capabilities).
      operationId: updateAccount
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
              $ref: '#/components/schemas/UpdateAccountRequest'
            example:
              display_name: Ada Stores Ltd
              fields:
                business_profile:
                  url: https://adastores.example
              capabilities:
                usd_card_payments:
                  requested: true
      responses:
        '200':
          description: >-
            The account, including any requirements the newly requested
            capability just surfaced and the effect of any fields supplied.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/OrganizationResponse'
              example:
                id: acct_3Wq8ZfT1yHnJ5sVe
                name: Ada Stores
                owner_user_id: usr_5e0b74c8a213
                parent_organization_id: acct_7KpQ2mNv4XbR9dLc
                country: NG
                fee_handling: account_pays_fee
                enabled_payment_methods: null
                adaptive_pricing: true
                balance_currencies:
                  - NGN
                phone_number: null
                company_name: null
                enabled_capabilities:
                  - payouts
                capabilities:
                  payouts:
                    status: active
                    requested: true
                    status_details: null
                    international: false
                    goes_live_automatically: true
                  platform_transfers:
                    status: restricted
                    requested: true
                    status_details:
                      - code: restricted_other
                        resolution: contact_support
                    goes_live_automatically: true
                  conversions:
                    status: pending
                    requested: true
                    status_details: null
                    goes_live_automatically: false
                requirements:
                  currently_due:
                    - company.tax_identification_number
                  eventually_due: []
                  past_due: []
                  pending_verification:
                    - company.documents.registration
                  errors:
                    - requirement: company.documents.memart
                      field: company.documents.memart
                      code: unreadable
                      reason: The document image was too blurry to read.
                  current_deadline: null
                is_active: true
                created_at: '2026-08-01T09:12:44.000Z'
                updated_at: '2026-08-07T11:04:22.518Z'
                responsibilities:
                  fees:
                    collector: platform
                  losses:
                    collector: platform
                  requirements:
                    collector: bachs
                dashboard: express
                dashboard_features:
                  view_payments: true
                  payout_schedule: true
                  manual_payouts: false
                  change_payout_destination: false
                  refunds: false
                dashboard_access: active
        '400':
          $ref: '#/components/responses/BadRequest'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '404':
          $ref: '#/components/responses/NotFound'
        '409':
          description: >-
            Another write to this account is still saving
            (`account_write_in_progress`). Send it again in a moment.
          content:
            application/json:
              example:
                detail: >-
                  This account is still saving an earlier change. Try again in a
                  minute.
                error_code: account_write_in_progress
      security:
        - ApiKeyAuth:
            - connected_accounts:write
components:
  schemas:
    UpdateAccountRequest:
      type: object
      properties:
        capabilities:
          type: object
          nullable: true
          additionalProperties:
            $ref: '#/components/schemas/CapabilityRequest'
          description: >-
            Capabilities to ask for or withdraw, keyed by name, as on create.
            `requested: false` withdraws one that has not gone live: a live one
            returns `400 capability_active`, one our team turned off returns
            `400 capability_disabled`. See
            [Capabilities](/connect/capabilities).
          example:
            usd_card_payments:
              requested: true
        configuration:
          type: object
          additionalProperties:
            $ref: '#/components/schemas/AccountConfigurationOptions'
          description: >-
            Not used on the new Connect. Sending it returns `400
            configuration_not_used`; send `capabilities` instead. Accepted only
            from a platform not yet moved, until the old API stops on 22
            December 2026. See [Moving to the new
            Connect](/connect/migrate/overview).
          deprecated: true
        display_name:
          type: string
          description: The account's public name. Omit to leave it unchanged.
        contact_email:
          type: string
          format: email
          description: >-
            Where onboarding correspondence for the account is sent. Omit to
            leave it unchanged. It must be the person's own email: an alias with
            a `+`, your own email or a teammate's, or any address on your
            company domain is refused with `400 email_not_persons_own`.
        fields:
          type: object
          additionalProperties: true
          description: >-
            Requirement values, keyed the way the account's requirements name
            them: `business_profile.*`, `tos_acceptance.*`, `company.*`,
            `persons[]` (with `bvn` for a Nigerian person) and
            `payout_destination`. A key we do not know returns `400
            INVALID_REQUIREMENT_FIELD` with `code: unknown_field`, so a field we
            ignored never looks like a field we took. See
            [Requirements](/connect/requirements).
        balance_currencies:
          type: object
          nullable: true
          additionalProperties:
            type: boolean
          description: >-
            Which currencies the account holds, keyed by currency code. Holding
            a currency decides what the account settles in; a one-time checkout
            can be priced in any supported currency regardless. A recurring
            checkout is the exception and must be priced in a held currency, so
            set this before the account sells subscriptions in its own market. A
            new account holds only USD. Send `true` to add a currency and
            `false` to remove one. Omitthe field and nothing changes. USD is
            always held and cannot be removed. A currency Bachs cannot settle in
            is rejected with `400`.
          example:
            NGN: true
        dashboard:
          type: string
          enum:
            - none
            - express
            - full
          description: >-
            Fixed at creation on the new Connect. Sending a different value
            returns `400 dashboard_cannot_be_changed`; sending the current one
            changes nothing. See [Give an account a
            dashboard](/connect/seller-dashboard).
          example: express
        dashboard_features:
          type: object
          additionalProperties: false
          properties:
            payout_schedule:
              type: boolean
              description: Let the person change how often they are paid out.
            manual_payouts:
              type: boolean
              description: Let the person withdraw by hand.
            change_payout_destination:
              type: boolean
              description: >-
                Let the person add and change the bank account, mobile money or
                wallet they are paid to.
            refunds:
              type: boolean
              description: Let the person refund their own payments.
          description: >-
            What the person may change from their dashboard. Every switch starts
            off. Send only the switches you want to change; the rest keep their
            value. `view_payments` is always on and cannot be sent. These
            switches limit the person only, never your API key. See [Give an
            account a dashboard](/connect/seller-dashboard).
          example:
            payout_schedule: true
      description: >-
        The one account write. Set contact details, request capabilities and
        satisfy requirement fields in a single call. Anything you leave out is
        unchanged.
    OrganizationResponse:
      type: object
      properties:
        id:
          type: string
          description: Unique identifier for the account.
          example: acct_7KpQ2mNv4XbR9dLc
        name:
          type: string
          nullable: true
          description: The account's display name.
          example: Ada Stores
        owner_user_id:
          type: string
          description: >-
            The user that owns the account. For an account you own this is a
            service user Bachs created; you never authenticate as it.
          example: usr_7b3e19d24c0a
        parent_organization_id:
          type: string
          nullable: true
          description: >-
            The platform this account is connected to, or `null` when it is a
            platform in its own right.
          example: acct_7KpQ2mNv4XbR9dLc
        country:
          type: string
          nullable: true
          description: >-
            Two-letter ISO 3166-1 country code. Decides which requirements the
            account is given.
          example: NG
        entity_type:
          type: string
          enum:
            - company
            - individual
          nullable: true
          description: >-
            What kind of legal person the account is, which together with
            `country` decides the requirements it is given. `company`: a
            registered entity, asked for registration and ownership details.
            `individual`: a natural person, asked only for their own identity.
          example: company
        fee_handling:
          type: string
          enum:
            - account_pays_fee
            - customer_pays_fee
          description: >-
            Who absorbs processing fees at checkout. `account_pays_fee`:
            deducted from the amount you receive. `customer_pays_fee`: added to
            what the customer pays.
          example: account_pays_fee
        enabled_payment_methods:
          type: object
          nullable: true
          additionalProperties: true
          description: >-
            One entry per exact corridor (`USD_CARD`, `NGN_CARD`,
            `NGN_BANK_TRANSFER`, `MOMO_GHS` to `MOMO_ZMW`, `CRYPTO`). See
            [payment method support](/guides/payments/payment-method-support).
            Each value has an `enabled` boolean; `CRYPTO` additionally carries a
            `currencies` map since it covers several asset/network pairs.
        adaptive_pricing:
          type: boolean
          description: >-
            When `true`, customers are shown prices in their local currency
            where one is available.
          example: true
        balance_currencies:
          type: array
          items:
            type: string
          description: Currencies this account is configured to hold a balance in.
          example:
            - NGN
            - USD
        phone_number:
          type: string
          nullable: true
          description: Contact phone number, including country code.
          example: '+2348012345678'
        company_name:
          type: string
          nullable: true
          description: Registered company name, when the account is a company.
          example: Ada Stores Limited
        enabled_capabilities:
          type: array
          nullable: true
          items:
            type: string
          description: >-
            Names of the capabilities on for this account. On the new Connect
            they carry the new names. A convenience view of `capabilities`.
          example:
            - payouts
            - platform_transfers
        capabilities:
          type: object
          nullable: true
          additionalProperties:
            $ref: '#/components/schemas/AccountCapabilityStatus'
          description: >-
            Each capability's `status` and `status_details`, keyed by capability
            name. Populated on single-account reads only; `null` on list items.
            See
            [Capabilities](/connect/capabilities#read-where-a-capability-stands).
        requirements:
          allOf:
            - $ref: '#/components/schemas/AccountRequirements'
          nullable: true
          description: >-
            Outstanding requirements for this account. Populated on
            single-account reads only; `null` on list items.
        is_active:
          type: boolean
          description: >-
            When `false`, the account is deactivated and cannot authenticate or
            move funds.
          example: true
        created_at:
          type: string
          description: When the account was created, ISO 8601 in UTC.
          example: '2026-08-01T09:12:44.000Z'
        updated_at:
          type: string
          description: When the account was last updated, ISO 8601 in UTC.
          example: '2026-08-07T11:04:22.518Z'
        responsibilities:
          allOf:
            - $ref: '#/components/schemas/ResponsibilitiesResponse'
          nullable: true
          description: >-
            Who pays our fees, who covers the account's losses, and who collects
            its details. `null` when this object is not an account you own.
        configuration:
          type: object
          nullable: true
          additionalProperties:
            $ref: '#/components/schemas/AccountConfigurationOptions'
          description: >-
            Left out on the new Connect, where an account has no roles. Returned
            only to a platform not yet moved, until 22 December 2026. See
            [Moving to the new Connect](/connect/migrate/overview).
          deprecated: true
        dashboard:
          type: string
          enum:
            - none
            - express
            - full
          description: >-
            The account's access mode. See [Give an account a
            dashboard](/connect/seller-dashboard).
          example: express
        dashboard_features:
          type: object
          properties:
            view_payments:
              type: boolean
            payout_schedule:
              type: boolean
            manual_payouts:
              type: boolean
            change_payout_destination:
              type: boolean
            refunds:
              type: boolean
          description: >-
            All five switches. `view_payments` is `true` in `express` and `full`
            mode. In `none` mode every switch reads `false`, because nobody logs
            in; the switches you set come back if you raise the mode.
          example:
            view_payments: true
            payout_schedule: true
            manual_payouts: false
            change_payout_destination: false
            refunds: false
        dashboard_access:
          type: string
          enum:
            - not_invited
            - invited
            - active
          description: >-
            `not_invited`: nobody has logged in yet. `invited`: a `full` invite
            is out, and nobody has accepted it yet. `active`: the person behind
            the account has logged in at least once, or accepted the `full`
            invite.
          example: not_invited
        liveness_owed:
          type: boolean
          nullable: true
          description: >-
            `true` when the person behind the account still owes the identity
            check. On the new Connect each person does it on their own identity
            link. Only on a single-account read. See
            [Onboarding](/connect/onboarding#the-identity-check).
          example: false
    CapabilityRequest:
      type: object
      properties:
        requested:
          type: boolean
          default: false
          description: >-
            Set to `true` to ask for this capability, which adds the
            requirements it needs. Asking switches nothing on by itself. On
            update, `false` withdraws a capability that has not gone live yet.
            See [Withdraw a
            capability](/connect/capabilities#withdraw-a-capability).
          example: true
        international:
          type: boolean
          nullable: true
          description: >-
            Only `payouts` takes it. `true` lets the account be paid out to
            mobile money and to banks outside Nigeria, and requests `payouts`
            too, so `requested` can be left out. `false` turns it off without
            withdrawing `payouts`. Left out, nothing about it changes.
            `requested: false` with `international: true` is rejected with `422
            VALIDATION_ERROR`. On any other capability it is rejected with `400
            capability_option_not_supported`, and only the account's platform
            can set it (`400 capability_option_platform_only`). See
            [International
            payouts](/connect/capabilities#international-payouts).
          example: true
    AccountConfigurationOptions:
      type: object
      description: >-
        Old API only: a role under `configuration`, with capabilities named
        under it. Refused on the new Connect (`400 configuration_not_used`). See
        [Moving to the new Connect](/connect/migrate/overview).
      properties:
        capabilities:
          type: object
          nullable: true
          additionalProperties:
            $ref: '#/components/schemas/CapabilityRequest'
          description: >-
            Old API only. Capabilities named under a role. Use the top-level
            `capabilities` instead.
    AccountCapabilityStatus:
      type: object
      properties:
        status:
          type: string
          enum:
            - active
            - pending
            - restricted
            - unsupported
            - rejected
          description: >-
            Where the capability stands. `active`: on. `pending`: we are
            checking what was given. `restricted`: off, usually because
            information is owed. `unsupported`: this account's country or kind
            of business cannot have it. `rejected`: the account was rejected, by
            us or by you. Only `active` lets the account use it.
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
            Why the capability is not `active`, as `{code, resolution}`; `null`
            when it is. `resolution` is `provide_info`, `contact_support` or
            `no_resolution`. The list of codes is being shortened; see [Every
            change](/connect/migrate/changes).
        international:
          type: boolean
          description: >-
            Only on `payouts`, and left out of every other capability. `true`
            when the account can be paid out to mobile money and to banks
            outside Nigeria. See [International
            payouts](/connect/capabilities#international-payouts).
          example: false
        goes_live_automatically:
          type: boolean
          example: false
          description: >-
            `true` when the capability switches on by itself once its checks
            pass; `false` when our team decides.
    AccountRequirements:
      type: object
      description: >-
        The account-wide roll-up of outstanding requirements. Populated on
        single-account reads only.
      properties:
        currently_due:
          type: array
          items:
            type: string
          description: Field keys required now.
          example:
            - company.registration_number
        eventually_due:
          type: array
          items:
            type: string
          description: Field keys required later, once a threshold or stage is reached.
          example: []
        past_due:
          type: array
          items:
            type: string
          description: Field keys that were required by a date now passed.
          example: []
        pending_verification:
          type: array
          items:
            type: string
          description: Field keys provided and being checked.
          example:
            - persons.per_3a91c0d7.identity_check
        errors:
          type: array
          items:
            $ref: '#/components/schemas/RequirementError'
          description: >-
            Fields that were provided and then rejected, as distinct from fields
            that are missing.
        entries:
          type: array
          items:
            $ref: '#/components/schemas/RequirementEntry'
          description: >-
            Per-field view of the same requirements, each carrying the
            capabilities it blocks.
        values:
          type: array
          items:
            $ref: '#/components/schemas/TaskValueItem'
          description: >-
            Only present with `include=requirements.values`. Account-level
            fields and their current values, for reading back what was submitted
            and prefilling an edit. Sensitive fields are listed as provided and
            never echoed. People are returned separately under `persons`.
        persons:
          type: array
          items:
            type: object
            additionalProperties: true
          description: >-
            One entry per person on the account, rolled up rather than split
            into fields. Each entry carries `id`, `first_name`, `last_name`,
            `dob`, `address`, `address_reference_data`, `relationship`,
            `id_document_provided`, and `verification_status`. Identity
            documents are summarised by the `id_document_provided` flag and
            never returned. Only present with `include=requirements.values`.
        current_deadline:
          type: string
          format: date-time
          nullable: true
          description: >-
            The soonest deadline across everything outstanding, for a single
            banner. Null when no outstanding field carries one.
    ResponsibilitiesResponse:
      type: object
      properties:
        fees:
          type: object
          description: Who collects the Bachs processing fee on this account's charges.
          properties:
            collector:
              type: string
              enum:
                - platform
                - bachs
              description: >-
                `bachs`: the fee comes out of the charge and the account settles
                net. `platform`: the platform absorbs the fee and the account
                settles gross. Set when the account is created and immutable
                afterwards.
              example: bachs
        losses:
          type: object
          description: Who covers the account's losses.
          properties:
            collector:
              type: string
              enum:
                - platform
                - bachs
              description: >-
                `platform`: you cover any shortfall and hold the controls.
                `bachs`: we cover it and the account deals with us directly.
                Fixed at creation.
              example: platform
        requirements:
          type: object
          description: Who collects the account's details. Worked out, never set.
          properties:
            collector:
              type: string
              enum:
                - platform
                - bachs
              description: >-
                `platform` only when you cover the account's losses and it has
                no dashboard. Otherwise `bachs`: we collect on our onboarding
                page, so nobody is asked the same thing twice.
              example: bachs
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
    RequirementError:
      type: object
      properties:
        requirement:
          type: string
          description: The requirement that was turned down.
          example: persons.per_3a91c0d7.identity_check
        field:
          type: string
          description: The same key as `requirement`.
          example: persons.per_3a91c0d7.identity_check
        code:
          type: string
          nullable: true
          description: Machine-readable rejection reason.
          example: identity_check_failed
        reason:
          type: string
          nullable: true
          description: Human-readable rejection reason, safe to show the account holder.
          example: The face in the selfie did not match the photo on the ID.
    RequirementEntry:
      type: object
      description: >-
        One outstanding requirement and what it holds up. The buckets say what
        is missing; this says what breaks while it is. Prefer this over the
        buckets when an account holds more than one capability.
      properties:
        field:
          type: string
          description: Canonical field key.
          example: company.registration_number
        status:
          type: string
          description: The bucket this entry is in.
          enum:
            - currently_due
            - eventually_due
            - past_due
            - pending_verification
          example: currently_due
        restricts_capabilities:
          type: array
          items:
            type: string
          description: >-
            Capabilities this field blocks. Empty when no capability the account
            holds requires it.
          example:
            - payouts
        errors:
          type: array
          items:
            type: object
            properties:
              code:
                type: string
                nullable: true
              reason:
                type: string
                nullable: true
          description: Verification or rejection errors for this field.
        resolution:
          type: string
          enum:
            - api
            - review
          description: >-
            Who can act on this field. `api`: yours to supply, through the
            account update or the persons subresource. `review`: already
            provided and sitting with us, so re-sending it achieves nothing.
            Treat an unrecognized value as not yours to resolve.
          example: api
        deadline:
          type: string
          format: date-time
          nullable: true
          description: When this field must be resolved by, if a deadline was set.
    TaskValueItem:
      type: object
      description: >-
        One field's current value, for reading back what the account already
        provided and prefilling an edit form.
      properties:
        field:
          type: string
          description: Canonical key for the field, the same key you submit it under.
          example: business_profile.url
        label:
          type: string
          description: >-
            Human-readable name for the field, safe to show the account holder
            verbatim.
          example: Business website
        group:
          type: string
          nullable: true
          description: >-
            Which onboarding section the field is shown in:
            `identity_verification`, `business_ownership`,
            `product_information`, or `bank_verification`. Note this is a
            coarser grouping than the `group` on a checklist field. `null` when
            the field maps to no section.
          example: product_information
        provided:
          type: boolean
          description: >-
            Whether the account has a value for this field. A sensitive field
            reports `provided: true` with no `value`.
          example: true
        sensitive:
          type: boolean
          description: >-
            When `true`, the value is never echoed back: `value` stays `null`
            and `display` reads `Provided`. Identity documents and bank account
            numbers are sensitive, so an edit form has to collect them again
            rather than prefill them.
          example: false
        value:
          nullable: true
          description: >-
            The raw value, suitable for prefilling an edit form. Always `null`
            when `sensitive` is `true`.
          example: https://adastores.example
        display:
          type: string
          nullable: true
          description: >-
            One-line summary of the value for a review card. `Provided` for a
            sensitive field, and `null` when nothing has been provided.
          example: https://adastores.example
        reference_data:
          type: object
          nullable: true
          additionalProperties: true
          description: >-
            Resolved labels for a value that is stored as a code, such as the
            name behind a bank code, so a review card does not have to look them
            up. `null` when the field has nothing to resolve.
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