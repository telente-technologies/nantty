# Azure staging money migrations

The protected migration workflow runs the existing `goMoney --migrate-money` entry point in a pre-provisioned manual Container Apps job. It uses the same digest-pinned, published image as the backend deployment. A successful run produces a receipt bound to the image, source commit, subscription, resource group and region. Backend staging refuses a go-money deployment without a matching successful receipt.

## Prerequisites

Create and review the following separately before enabling the workflow.

- Environments `azure-money-migrations-plan` and `azure-money-migrations-apply` with identical `MONEY_MIGRATION_TARGET`, `RESOURCE_GROUP`, `AZURE_SUBSCRIPTION_ID` and `AZURE_LOCATION`. The target is the single go-money entry in the backend target map. Use the successful image publication's run ID, source SHA and digest.
- The apply environment must require independent reviewers with self-review disabled. Configure `AZURE_CLIENT_ID` and `AZURE_TENANT_ID` for a narrowly scoped GitHub OIDC identity. Restrict its federation to this exact environment and grant only the job read/start/execution-read permissions needed.
- An existing staging-tagged `nantty-stg-money-migrations` job in the selected subscription, resource group and region. Configure manual trigger, one replica, completion count one, retry limit zero, arguments `--migrate-money`, and the `MONEY_MIGRATION_DATABASE_URL` secret reference. Verify the secret targets the staging database and the dedicated `svc_migrator` role. Configure registry access separately. Never place a database URL in GitHub variables or the job command.
- Review the migration files, backups, restore procedure and compatibility with running revisions before approving. A successful migration is not a rollback mechanism. If a migration fails or times out, inspect the execution and migration state before any retry. A dirty migration requires a reviewed recovery procedure.

## Execution

Dispatch **Azure staging money migrations** on main with the two explicit authorization inputs. Review the plan and protected apply gate. After success, set `MONEY_MIGRATION_RUN_ID` in both backend staging environments to that run ID. The backend workflow verifies the receipt before applying the corresponding image. Receipts expire after 30 days, so retain evidence under the project's approved retention policy.

This covers the money deployable's scoped Go migrations only. Other Go deployables and TypeScript/Prisma migrations still need individually reviewed execution paths. No resources are created by these workflows. Azure execution, database permissions and recovery have not been verified against a live staging project.
