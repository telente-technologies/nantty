# Azure admin desktop staging

The protected workflow builds an unsigned Linux Debian staging package on GitHub. It opens the hosted admin staging site and permits top-level navigation only to the exact staging admin and identity origins. New windows are denied. The remote site receives no Tauri remote capabilities. This package is for controlled testing and is not a signed public release.

The staging DNS and HTTPS endpoints must exist first. Verify login, MFA, session revocation, navigation restrictions and the packaged application on a supported Linux device before distribution. Windows and macOS packages and code signing remain separate work.

To publish, configure the azure-desktop-apply environment with independent required reviewers, self-review disabled, and main-only deployment restrictions. Set AZURE_CLIENT_ID, AZURE_TENANT_ID, AZURE_SUBSCRIPTION_ID, RESOURCE_GROUP, AZURE_LOCATION, DESKTOP_STORAGE_ACCOUNT and DESKTOP_STORAGE_CONTAINER. Use a scoped OIDC identity with storage account read access and blob data access limited to the private staging container. The account must be tagged staging and disallow public blob access.

Dispatch the workflow on main with publish-private-staging-desktop. Publication never creates storage or overwrites blobs. The package and checksum are stored under the commit SHA, with the checksum uploaded last. Reconcile any partial upload before retrying. Retrieve through authorized Azure access and verify SHA256SUMS before installation.
