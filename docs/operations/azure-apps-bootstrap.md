# Azure staging application bootstrap

The [bootstrap workflow](../../.github/workflows/azure-apps-bootstrap.yml) creates Container Apps in an existing staging Container Apps environment. It accepts the same digest-pinned targets used by the web and backend deployment workflows. It verifies their successful main-branch publication artifacts before planning. A money target additionally requires the matching protected migration receipt.

The workflow never creates databases, queues, storage, DNS records, certificates, identities or a Container Apps environment. Those dependencies must exist and be approved separately. A successful bootstrap is not proof of end-to-end staging.

## Configuration

Create the `azure-apps-plan` and `azure-apps-apply` GitHub environments with identical target configuration. Restrict both to main. Require independent reviewers and prevent self-review for apply. Use separate federated identities with exact environment subjects.

- Set `AZURE_SUBSCRIPTION_ID`, `AZURE_TENANT_ID`, `AZURE_CLIENT_ID`, `AZURE_PLAN_CLIENT_ID` and `AZURE_APPLY_CLIENT_ID`. Plan needs resource read and state-container access. Apply needs narrowly scoped Container Apps write access and state-container access.
- Set `RESOURCE_GROUP` to the approved `nantty-stg-*` group, `AZURE_LOCATION` to its canonical region identifier, `CONTAINER_ENVIRONMENT_ID` and `APP_IDENTITY_ID` to existing resources in that group. The identity needs Key Vault secret read access.
- Set `STATE_ACCOUNT`, `STATE_CONTAINER` and `STATE_RESOURCE_GROUP` to the existing Terraform state storage. This stack uses its own fixed state key `nantty-azure-apps-staging.tfstate`. Enable state protection and recovery.
- Set `REGISTRY_USERNAME` and `REGISTRY_SECRET_ID` to the GHCR pull identity and its Key Vault secret URI. Use a read-only package credential. Never place its value in GitHub variables.
- Set `APP_TARGETS` to the union of selected web and backend target maps. Each entry uses `name`, `image`, `health_url`, `publish_run_id` and `source_sha`. Set `MONEY_MIGRATION_RUN_ID` for go-money.
- Set `APP_CONFIG` to a map with exactly the same keys. Each entry specifies `external`, `cpu`, `memory`, `min_replicas` and `max_replicas`. Optional `environment` contains nonsecret settings only. Optional `secret_environment` maps environment variable names to Key Vault secret URIs. Provide the actual service-specific configuration and network connectivity before approval. Private backend services cannot use external ingress. Only the gateway, realtime service and web applications may be public.

## Approval and recovery

Dispatch on main for a create-only plan. Review target configuration, resource counts, costs, provider prerequisites and recovery procedures. To request creation, dispatch with `authorize-azure-staging-bootstrap` and approve the protected apply environment. The apply job regenerates the plan and requires the same digest. Updates, replacements, imports and deletions are rejected.

The application deployment workflows own revision images and traffic after bootstrap. Terraform ignores those fields and secret reference changes. Review secret-reference changes separately and use versionless Key Vault references where appropriate. Future infrastructure updates require a separately reviewed workflow.

After creation, configure custom domains, DNS and TLS, validate application configuration, and run the protected web/backend deployment and smoke workflows. External ingress defaults to the Azure hostname until custom domains are bound. Private services require in-environment smoke tests. Live Azure provisioning, provider validation and full product journeys remain unverified until the workflows run in the authorized staging project.
