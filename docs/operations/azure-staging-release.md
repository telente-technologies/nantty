# Azure staging releases

A main-branch push affecting application, service, shared package or container sources starts [image publication](../../.github/workflows/azure-staging-release.yml). A successful publication triggers [protected staging deployment](../../.github/workflows/azure-staging-release-deploy.yml). The workflow binds published image digests to the exact source commit and configuration. It rejects stale main commits, untrusted runs and changed configuration.

## Setup

Configure `azure-release-plan`, `azure-release-publish` and `azure-release-apply` with identical `WEB_TARGETS`, `BACKEND_TARGETS`, `PUBLIC_BUILD_CONFIG`, `RESOURCE_GROUP`, `AZURE_SUBSCRIPTION_ID` and `AZURE_LOCATION`. Targets use the existing web/backend target schemas and start from previously verified image references. Restrict environments to main. Require independent reviewers with self-review disabled for publish and apply. Publish requires GHCR package write access. Apply requires package and Actions read access, and a scoped Azure OIDC identity configured with `AZURE_CLIENT_ID` and `AZURE_TENANT_ID`.

Publication builds every configured target on hosted runners with at most three builds in parallel. Review runner and registry costs before enabling. Configure actual public frontend build settings in `PUBLIC_BUILD_CONFIG`; never include secrets. The bootstrap, DNS and TLS workflows remain separately approved.

## Dependency preflight

Set DEPENDENCY_TARGETS in each release environment to a JSON map of resource IDs for container_environment, postgres, cache, broker, storage and vault. Each resource must be in the approved staging resource group and region, tagged environment=staging. The broker must be the Container App running RabbitMQ. The deployment identity needs read access to these resources. The release plan binds these IDs into its approval digest, and deployment checks their metadata before changing traffic.

This check does not provision dependencies or prove database migrations, connectivity, credentials, message delivery, object storage compatibility or backup recovery. Verify those separately through readiness and controlled workflow smoke tests. Keep the existing RabbitMQ and storage contracts until replacements are validated.

## Retry a release

The image workflow can be dispatched on main after a failed or stale release. It rebuilds the current main commit and uses the same publication and independent deployment approval gates. Dispatches on other branches cannot publish or deploy. Schema changes still require the separately reviewed migration path.

## Coverage evidence

The image workflow publishes a release-coverage.json artifact and a job summary listing configured and missing frontend and backend targets. This is configuration coverage, not proof of deployment. The money service requires a separate migration and deployment. Managed email delivery and desktop distribution are outside this release workflow and require separate verification. Do not describe staging as complete until those paths and all configured targets have passed their own checks.

## Safety and recovery

Deployment compares the published configuration with the current environment settings and requires a matching plan digest at apply. It checks staging resource IDs, region, tags, readiness and revision traffic. On failure it attempts to restore and verify prior traffic for all targets. Backend deployments also probe the configured HTTPS readiness URL after traffic changes and after rollback. The hosted runner must be able to reach these URLs; redirects and non-200 responses fail verification. Inspect the workflow logs and Azure revisions if rollback verification fails.

The automatic path excludes `go-money` until its image has a successful protected migration receipt. Deploy it through the [money migration workflow](azure-money-migrations.md) and the manual backend workflow. Changes to migration files, SQL or Prisma schemas block automatic deployment until reviewed and deployed through the manual path. Other schema changes require reviewer inspection. No migrations are run automatically.

A newer main commit invalidates an in-flight release. If that commit did not change a watched source path, use the protected manual deployment path after reviewing the current image and schema. Keep target baselines current after manual releases. Live Azure execution and full product journeys remain unverified until authorized workflows complete.
