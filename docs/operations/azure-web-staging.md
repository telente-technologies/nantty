# Azure web staging

This manual workflow deploys existing standalone frontend images to existing Azure Container Apps. No infrastructure is created. It does not build images, configure DNS, provision an environment, or establish backend connectivity. PR #205 supplies the standalone container contract, included here so this branch can validate it independently.

## Prerequisites

Complete the separately authorized foundation and provision the Container Apps environment, registry, ingress, certificates, identities and application dependencies through an independently reviewed process. Use multiple revision mode with traffic pinned to exactly one healthy revision at 100%. Configure registry pull access on each app. Require one container per app, ingress on port 3000, and an HTTP readiness probe on port 3000 using the health path below. The health hostname must match the ingress FQDN or a configured custom domain. Supply runtime secrets through Container Apps secret references and build public Next.js variables into the image using the standalone Dockerfile. Never put secrets in build arguments.

Configure GitHub environments `azure-web-staging-plan` and `azure-web-staging-apply` with main-only deployment branch restrictions. Require independent reviewers and prevent self-review on apply. Protect main and workflow changes. Configure identical `WEB_TARGETS`, `RESOURCE_GROUP` and `AZURE_SUBSCRIPTION_ID` environment variables on both. Configure `AZURE_CLIENT_ID` and `AZURE_TENANT_ID` on apply with a dedicated OIDC identity scoped to the existing staging apps. Configure the federated subject for the apply environment. The plan job performs offline validation only.

`WEB_TARGETS` is a JSON object keyed by supported app name (admin, ads, developer, sandbox, seller, studio, web, webapp). Names must match the checked-in [target manifest](../../infra/azure/web-staging/targets.json). Select the apps to deploy and replace the example image and hostname with approved values.

```json
{"web":{"name":"nantty-stg-web","image":"ghcr.io/example/nantty-web@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","health_url":"https://web.example/"}}
```

Use the public staging origin with /login for admin and webapp and / for the other apps. Health checks require a successful HTTPS response without redirects. Confirm build-time public origins and application dependencies before authorization. The image must already exist and be independently verified. PR #205 provides standalone builds and smoke checks only. Its smoke workflow does not publish images. Before dispatch, an independently authorized publishing pipeline must build the corrected #205 standalone contract with staging public origins, publish each image to GHCR, and provide the immutable digest. Configure package access for the repository Actions token and the Container Apps pull identity. The apply job authenticates to GHCR and inspects every digest before Azure login or any app update. Missing, inaccessible or non-GHCR images fail the job. This workflow does not publish images or establish their provenance; verify the publishing run and source SHA before approval.

## Operation and recovery

Dispatch on main with `authorize-paid-staging` only after reviewing costs and obtaining paid-resource authorization. Review the configuration digest and approve the protected apply environment. The workflow checks protection and configuration binding before login. It updates each existing app, waits for the new revision to become healthy, shifts traffic and checks the public endpoint. On failure it attempts to restore previous traffic for every touched app in reverse order and verifies public health. A failed rollback requires an authorized operator to inspect revision traffic and restore the last known healthy revision. Interrupted runners may also require manual recovery. Old revisions remain available and may incur cost; manage retention separately.

No live deployment or Azure connectivity has been verified. GitHub-hosted validation exercises offline contracts only. Configure permissions, environment protections and cost controls before dispatch.
