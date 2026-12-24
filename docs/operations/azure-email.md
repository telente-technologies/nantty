# Azure staging email

The notifications service supports `EMAIL_PROVIDER=azure` alongside the existing SES adapter. Configure `AZURE_EMAIL_ENDPOINT` as the HTTPS Communication Services endpoint, `AZURE_EMAIL_IDENTITY_CLIENT_ID` as the user-assigned managed identity client ID and `EMAIL_FROM_ADDRESS` as a sender on the verified linked email domain. The Container App must have that identity assigned and permission to send email on the specific Communication Services resource. Never put access tokens in environment variables.

The adapter requests a managed identity token for Communication Services and checks the send operation before marking submission successful. An operation success does not establish mailbox delivery. Retries query the original operation ID to avoid duplicate sends. An unconfirmed operation requires reconciliation; the worker does not resubmit it automatically. Marketing is blocked on Azure until authenticated delivery/bounce feedback and suppression processing are integrated and verified.

Provision the Communication Services resource, email domain, DNS verification, identity assignment and scoped role through the protected staging infrastructure process. Verify a controlled transactional message and delivery/bounce telemetry before enabling staging traffic. No live send or Azure deployment is verified by the unit tests.

References

- https://learn.microsoft.com/en-us/rest/api/communication/email/email/send
- https://learn.microsoft.com/en-us/rest/api/communication/authentication
- https://learn.microsoft.com/en-us/azure/container-apps/managed-identity
