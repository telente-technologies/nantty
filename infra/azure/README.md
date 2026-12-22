# Azure foundation

This is an unapplied Terraform foundation, not a deployment. It declares only a resource group and an unprivileged user-assigned workload identity. It creates no federation, role assignments, network, application, database, or Azure services. See the [ecosystem mapping](../../docs/architecture/azure-foundation.md).

The GitHub-hosted [validation workflow](../../.github/workflows/terraform-azure.yml) runs `terraform fmt -check`, `terraform init -backend=false`, `terraform validate`, and `terraform test` with a mocked AzureRM provider on pull requests changing the foundation or workflow, and by manual dispatch. It needs no Azure credentials and cannot plan or deploy real resources. The mocked plans check required inputs and resource relationships. Pull-request validation can run before merge; manual dispatch requires the workflow to exist on the default branch. These commands passed on commit `8f3ad55` in [GitHub-hosted agent run 49286810784](https://github.com/telente-technologies/nantty/actions/runs/49286810784); inspect the Actions results for the current commit.

The Terraform configuration requires explicit subscription ID, region (`location`), resource-group name, and workload-identity name; optional tags default to empty. The AzureRM provider version is pinned and automatic resource-provider registration is disabled. Provider registration must be separately reviewed and performed by an authorized administrator. The workflow initializes an ephemeral runner and does not commit its generated provider lock file; before any deployment, generate and review a lock file for the approved runner platforms in CI and commit it in a separate reviewed change.

The pinned [AzureRM 5.16.0](https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0) and [Terraform 1.17.3](https://github.com/hashicorp/terraform/releases/tag/v1.17.3) were the latest stable releases checked on 2026-12-15. Future updates require review and GitHub-hosted validation.

## Deployment is not enabled

There is deliberately no plan, apply, Azure login, OIDC token permission, backend, or deployment workflow. The default Terraform backend would be local; do not apply this configuration with local or ephemeral state. Before proposing deployment:

1. Approve the subscription, tenant, region, environment, naming, ownership, budget, resource-provider registration, and least-privilege permissions. Resource-group creation needs appropriately scoped permission; resource-group-only scope is insufficient to create the group.
2. Separately bootstrap an Azure Storage state account and container, with encryption, restricted network and access, recovery, and a [remote backend](https://developer.hashicorp.com/terraform/language/backend/azurerm) using Microsoft Entra ID and locking. Review state access and migration before adding backend configuration; do not place credentials in configuration or state.
3. Bootstrap a separate deployment principal: an Entra application/service principal or existing user-assigned identity. The workload identity declared here cannot bootstrap the first apply. Configure GitHub OIDC federation with exact repository and protected environment subject, trusted issuer and audience; assign only the required scoped roles, including separate state data-plane access. See [Microsoft's OIDC guide](https://learn.microsoft.com/en-us/azure/developer/github/connect-from-azure-openid-connect).
4. In a separately reviewed workflow, restrict the trusted branch and GitHub environment, require reviewers, use environment-scoped client, tenant and subscription IDs, grant `id-token: write` only to jobs requiring login, and use short-lived federation rather than client secrets. Separate read-only planning and approved applying identities where practical. Review and approve the exact plan before apply.
5. Verify the pinned provider lock, state isolation, identity permissions, region/service availability, security controls, cost, recovery, and GitHub Actions validation. An explicit deployment change and authorization are required; nothing here authorizes provisioning.

For a future, separately approved workflow only, the following login step follows the [Azure Login OIDC inputs](https://github.com/Azure/login/tree/v3.1.0#login-with-openid-connect-oidc-recommended). It is illustrative and is not included in the validation workflow. Its job must use a protected GitHub environment, set `id-token: write`, restrict trusted refs, and read the three values from that environment's secrets. Federation must match that environment's subject and the configured public-cloud audience.

```yaml
- uses: azure/login@v3.1.0
  with:
    client-id: ${{ secrets.AZURE_CLIENT_ID }}
    tenant-id: ${{ secrets.AZURE_TENANT_ID }}
    subscription-id: ${{ secrets.AZURE_SUBSCRIPTION_ID }}
```
