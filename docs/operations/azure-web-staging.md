# Azure web staging

This manual workflow deploys existing standalone frontend images to existing Azure Container Apps. No infrastructure is created. It does not build images, configure DNS, provision an environment, or establish backend connectivity. PR #205 supplies the standalone container contract, included here so this branch can validate it independently.

## Prerequisites

Complete the separately authorized foundation and provision the Container Apps environment, registry, ingress, certificates, identities and application dependencies through an independently reviewed process. Use multiple revision mode with traffic pinned to exactly one healthy revision at 100%. Configure registry pull access on each app. Require one container per app, ingress on port 3000, and an HTTP readiness probe on port 3000 using the health path below. The health hostname must match the ingress FQDN or a configured custom domain. Supply runtime secrets through Container Apps secret references and build public Next.js variables into the image using the standalone Dockerfile. Never put secrets in build arguments.

Configure GitHub environments `azure-web-staging-plan` and `azure-web-staging-apply` with main-only deployment branch restrictions. Require independent reviewers and prevent self-review on apply. Protect main and workflow changes. Configure identical `WEB_TARGETS`, `RESOURCE_GROUP` and `AZURE_SUBSCRIPTION_ID` environment variables on both. Configure `AZURE_CLIENT_ID` and `AZURE_TENANT_ID` on apply with a dedicated OIDC identity scoped to the existing staging apps. Configure the federated subject for the apply environment. The plan job performs offline validation only.

`WEB_TARGETS` is a JSON object keyed by supported app name (admin, ads, developer, sandbox, seller, studio, web, webapp). Names must match the checked-in [target manifest](../../infra/azure/web-staging/targets.json). Select the apps to deploy and replace the example image and hostname with approved values.

```json
{"web":{"name":"nantty-stg-web","image":"ghcr.io/telente-technologies/nantty-web@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","health_url":"https://web.example/"}}
```

Use the public staging origin with /login for admin and webapp and / for the other apps. Health checks require a successful HTTPS response without redirects. Confirm build-time public origins and application dependencies before authorization. The image must already exist and be independently verified. Use the manual [publisher](../../.github/workflows/frontend-staging-publish.yml) on main with the app and `publish-staging` authorization. Configure the `frontend-staging-publish` environment with required reviewers, prevent self-review, and restrict deployment to main before dispatch. The job fails closed if reviewer protection is absent. Set the environment variable `PUBLIC_BUILD_CONFIG` to a JSON object containing only public build inputs, for example `{"NEXT_PUBLIC_SITE_URL":"https://web.staging.example"}`. Include the origins required by the selected app and Studio's API, LiveKit, realtime and WHIP settings where applicable. Never supply secrets. Public values are embedded in the image and build metadata.

The publisher pushes `ghcr.io/telente-technologies/nantty-APP:COMMIT_SHA` and verifies the returned digest. Record the verified digest and publishing run SHA, then set the matching digest-qualified package in `WEB_TARGETS`. Configure repository Actions package access and Container Apps pull identity separately. The apply job verifies each exact app package digest before Azure login or any update. Digest existence alone does not establish source provenance, so review the publishing run and SHA before approval. No workflow publishes on push or pull request.
