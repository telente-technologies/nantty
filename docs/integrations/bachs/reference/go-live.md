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

# Create and verify your account

> Verify your account once to accept payments and withdraw funds. Build in the sandbox now; going live is a key swap.

To accept payments and withdraw funds on Bachs, your account goes through verification once. It confirms that every business on the platform is real, compliant, and aligned with our [acceptable-use policy](https://bachs.io/aup), across three things: your product, your identity, and your withdrawal account.

You don't have to wait to build. The [sandbox](https://docs.bachs.io/integrate/sandbox.md) mirrors production closely; once you're verified, going live means swapping your API keys.

> [!NOTE]
>
> We can't promise how long a review takes. Every submission is worked through to a decision. See [How long the review takes](#how-long-the-review-takes).

## What we ask for

Whether you're an individual or a registered business, verification covers three things.

**Your product.** Your website or a social link, or, if you have neither, a description of what you sell. The category it fits, and your acceptance of our terms. This is how we confirm your business fits our policy.

**Your identity.** Your name, date of birth and home address, and a hosted identity check: a government-issued ID and a selfie, to confirm you're real and that you match it. The ID types you can use depend on your country. In Nigeria you also give your BVN (Bank Verification Number) and type your NIN (National Identification Number) during the check. The name you give must be the name your BVN is registered to.

**A withdrawal account.** The bank account where your money lands. The name on it must match your verified identity, or your company's registered name if you're a business.

**If you're a registered business**, you also give:

* its registered name, registration number, how it is registered, and its registered address;
* its certificate of registration and a status report, plus its memorandum and articles, or a constitution for trustees and non-profits. A Nigerian business name has no memorandum, so it is not asked for one;
* every owner with 5% or more, each of whom does their own identity check, and in Nigeria types their NIN. Only you, as the person who acts for the business, give a BVN. Directors are named and give no ID.

We may ask for more later, such as a proof of address or a tax number. Anything new shows in **Settings > Verifications** and in the bar at the top of your dashboard.

## How the review works

After you submit, our team reviews your details. If we need anything else, such as a missing detail, a clearer document or an explanation, we send you a **request for information**. Requests are the only way we ask you for anything. If a request did not come through your dashboard, it is not from us.

**1. We send a request**

We send one as soon as we need something specific from you, and we email you about it.

**2. You see it in your dashboard**

A bar at the top of your dashboard says **Action needed**. Every request is also listed under **Settings > Verifications**, in **Requests for information**.

**3. You answer**

Click **Answer now** on the bar, or **Answer** on the request. Give the information or upload the document, and submit.

**4. We review your answer**

The request shows **We're reviewing** while we look at it. We close it, or ask again with the reason if we need more.

**Settings > Verifications** also lists the details you still need to add, and the status of each capability, such as USD card payments or payouts. A capability you are waiting for shows **Pending** while we review it.

### How you know you're verified

You're verified for something when its capability shows **Active** in **Settings > Verifications**, and we email you when we switch one on. Our team switches on each capability on your account, so they can come on at different times. You're fully verified when every capability you need shows **Active** and nothing is listed under what you still need to add. See [Request a capability](https://docs.bachs.io/guides/payments/request-a-capability.md) for what each status means.

> [!NOTE]
>
> Answer requests promptly. We may pause payments or payouts on an account that does not answer.

### How long the review takes

We can't promise a time. Each capability on your account waits for a person on our compliance team, and a review moves faster when you answer every request quickly. Your BVN is looked up in the national register as soon as you submit it. If the name does not match, it waits for a person. While a capability shows **Pending** and no request is waiting for you, there is nothing for you to do.

Some capabilities are reviewed on their own after your account is approved. USD card payments also need our card partner's approval, which can ask you for another ID. You can take payments with your other methods while you wait.

## Staying in good standing

To keep the platform trustworthy, we ask a few things of every merchant: keep customer complaints low, respond within 48 hours when we loop you into a support thread, and provide good service. Sustained unresponsiveness can lead to warnings, refunds to affected customers, or offboarding. We also monitor accounts continuously to prevent fraud, which is why a request for information can arrive after you're live, not only during onboarding.

Ready? [Start verification](https://app.bachs.io/signup) from your dashboard.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.