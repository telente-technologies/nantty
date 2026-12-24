# Azure staging domains

The [domain workflow](../../.github/workflows/azure-staging-domains.yml) connects explicitly selected public staging Container Apps to Cloudflare DNS and Azure-managed certificates. It creates missing records only. Existing records with a different value or proxy setting stop the operation. Production hostnames and private services are rejected.

## Prerequisites

Configure `azure-domains-plan` and `azure-domains-apply` with the same `DOMAIN_TARGETS`, `RESOURCE_GROUP`, `AZURE_SUBSCRIPTION_ID`, `AZURE_LOCATION` and `CLOUDFLARE_ZONE_ID`. Restrict both environments to main. `DOMAIN_TARGETS` maps public app keys to explicitly approved names under `staging.nantty.com`. Check the existing DNS records before choosing names.

Set `AZURE_CLIENT_ID` and `AZURE_TENANT_ID` for each environment's distinct OIDC identity. The plan identity needs Container Apps read access. The apply identity needs scoped hostname and certificate management permissions. Require independent reviewers and prevent self-review on apply.

Set `CLOUDFLARE_DNS_TOKEN` as an environment secret. The plan token needs zone and DNS read access. The apply token needs zone read and DNS edit access limited to the `nantty.com` zone. Never put tokens in repository variables.

## Execution

Dispatch on main without authorization to produce a read-only plan. Review the desired hostnames, current records and certificate prerequisites. Dispatch with `authorize-staging-dns-tls` to request protected apply. Apply repeats the preflight and requires the same plan digest.

The workflow creates DNS-only CNAME and ownership TXT records with TTL 600, checks public DNS propagation, binds Azure-managed certificates and checks HTTPS health. It never deletes or overwrites DNS. If binding or health verification fails, inspect the created records and Azure binding before retrying. Cleanup or changes to existing records require separate approval.

Azure-managed certificates require supported public ingress and successful domain validation. DNS-only records remain unproxied. Cloudflare proxying, WAF, custom certificate policies and private service routing require separate review. Live DNS, certificate issuance and end-to-end application verification remain unverified until an authorized staging run succeeds.
