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

# Submit your project

> How to add your open-source project to the Bachs community directory.

**1. Check eligibility**

* It's open-source with a permissive license.
* It's actually relevant to Bachs (SDK, plugin, integration, or boilerplate).
* It has a README with install instructions, usage, and its maintenance status.

**2. Add your entry via PR**

Edit community/projects.mdx and add a card + modal pair under the right `<Tab>`, using the same `SLUG` for both. Add the card inside the tab's card grid:

```mdx theme={"dark"}
<a href="#SLUG" className="project-card group flex flex-col gap-2 rounded-xl border border-gray-200 dark:border-gray-800 p-5 no-underline hover:shadow-md hover:border-primary dark:hover:border-primary-light transition">
  <Icon icon="ICON_NAME" size={20} />
  <span className="font-semibold text-gray-800 dark:text-white">PROJECT_NAME (LANGUAGE)</span>
  <span className="text-sm text-gray-600 dark:text-gray-400">One sentence on what your project does.</span>
  <span className="text-xs text-gray-500 dark:text-gray-500">By @your_github_handle</span>
  <span className="text-xs text-gray-500 dark:text-gray-500">`LANGUAGE` `FRAMEWORK` `CATEGORY`</span>
</a>
```

Then add the matching modal after the card grid, inside the same `<Tab>`:

````mdx theme={"dark"}
<div id="SLUG" className="project-modal-overlay">
  <div className="project-modal-box bg-white dark:bg-gray-900 border border-gray-200 dark:border-gray-800">
    <a href="#_" className="project-modal-close text-gray-400 hover:text-gray-800 dark:hover:text-white">&times;</a>

    <div className="prose prose-sm dark:prose-invert max-w-none">

    ### PROJECT_NAME (LANGUAGE)

    One sentence on what your project does.

    By [@your_github_handle](GITHUB_PROFILE_URL)

    `LANGUAGE` `FRAMEWORK` `CATEGORY`

    ```bash
    INSTALL_COMMAND
    ```

    One short usage example, the most common thing someone would do with it.

    [Repo](REPO_URL) · LICENSE
    </div>
  </div>
</div>
````

The inner `prose` wrapper matters: without it the paragraphs render without spacing and run together. Keep the blank line right after the `<div className="prose ...">` opening tag too, or the heading won't parse as markdown.

Open a pull request with that change.

**3. Or open a submission issue**

Prefer not to open a PR? [Open an issue](https://github.com/bachsHQ/bachsdocs-public/issues/new?template=community-project-submission.yml) with the "Community Project Submission" template instead. Include the repo URL, a one-sentence description, category (SDK, plugin, or boilerplate), primary language, an install/usage snippet, and license.

**4. Review and publish**

We review for relevance, accuracy, and safety. Approved entries are merged and show up in the [Project directory](https://docs.bachs.io/community/projects.md). We may remove entries later if they go unmaintained, are insecure, or turn out misleading.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.