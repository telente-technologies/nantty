# Azure ecosystem mapping

Status: Azure is an owner-approved staging target. This is an implementation and compatibility map, not evidence of a deployed or production-ready platform. The current Azure foundation Terraform provisions only a resource group and unprivileged workload identity. Application deployments and provider migrations remain incomplete. Existing application behavior and third-party integrations remain unchanged.

## Azure staging region decision

Target the Azure staging stack at **South Africa North (`southafricanorth`, Johannesburg)** because Nantty’s primary staging audience is in Nigeria and this is the nearest Azure region identified for the required container and PostgreSQL services. Approximate great-circle distances from Lagos are 4,508 km to Johannesburg, 5,099 km to West Europe/Amsterdam, 5,517 km to Qatar Central/Doha, and 5,883 km to UAE North/Dubai. These are geographic estimates, not measured network latency.

This target is conditional. Microsoft currently marks South Africa North as a **reserved-access region**. Do not assume the Microsoft for Startups subscription can create resources there. Verify subscription access in Azure before applying Terraform. Keep the GitHub workflow fail-closed if access, identity, or protected environment configuration is missing. Do not silently deploy the stack to another region.

Microsoft’s current region material lists Azure Container Apps and Azure Database for PostgreSQL Flexible Server in South Africa North. Azure Service Bus is available in every Azure region. The region also appears in Microsoft’s Azure Managed Redis regional material, but Nantty must still verify product SKU and subscription capacity before selecting it. Confirm current service/SKU availability and actual latency from Nigerian networks before any live staging deployment.

If the subscription cannot access South Africa North, record the denial and compare an alternate region against the complete required-service matrix and measured Nigeria-to-region latency before changing the selected location.

## Clients and compute

| Nantty surface | Candidate Azure mapping and integration work |
| --- | --- |
| Marketing `apps/web` | Azure Static Web Apps or static hosting behind Front Door, subject to routing and deployment review; existing hosting remains unchanged. |
| Buyer `apps/webapp`, Seller, Studio, Ads, Admin, Developer and Sandbox | Azure Container Apps for server-rendered Next.js/BFF containers behind Front Door; validate build artifacts, cookies, CSRF, routing and scaling. Developer and Sandbox remain separate apps. Isolate Sandbox credentials, data, compute and network from production; a separate environment/subscription is a candidate, not an implemented guarantee. |
| Mobile `apps/mobile` and Messenger `apps/messenger` | Expo/native binaries still ship through Apple/Google channels; Azure hosts backend endpoints, not the native clients. Push, store signing and release pipelines remain external responsibilities. |
| Admin desktop | The existing `apps/admin/src-tauri` client remains a signed desktop distribution; it uses the same protected application/API boundary, not a new Azure desktop service. Signing and release verification remain open. |
| Gateway, Go deployables, TypeScript services, Phoenix realtime and Python intelligence | Candidate Container Apps services using existing Dockerfiles and Azure Container Registry. Validate image build contexts, ports, internal HTTP/gRPC, migration jobs, autoscaling and persistent dependencies before deployment; the local Compose host-network configuration is not an Azure deployment configuration. Container Apps ingress supports HTTP and TCP, including WebSocket and gRPC, not a general UDP media endpoint. |

## Platform services and gaps

| Need | Candidate and limitations |
| --- | --- |
| HTTP edge and realtime | Azure Front Door Standard/Premium and WAF before approved web, gateway and Phoenix origins; use TLS, origin restrictions, health probes and route-specific caching. Disable caching for `/ws`; clients must reconnect and resync. WAF inspects the WebSocket handshake, not subsequent messages. Front Door is not a WebRTC UDP media proxy. [Front Door WebSocket documentation](https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/websocket). |
| Relational data and search | Azure Database for PostgreSQL Flexible Server retains service-owned schemas, transactional outboxes and PostgreSQL search. Check version, PostGIS and `pg_trgm` availability/allowlisting, migrations, roles, pooling, backups and tested restore before cutover. [Extension allowlisting](https://learn.microsoft.com/en-us/azure/postgresql/extensions/how-to-allow-extensions). Cosmos DB is not needed for this relational model; do not adopt it or install its agent kit unless a real Cosmos DB workload is selected. |
| Cache | Evaluate Azure Managed Redis against existing Valkey/Redis commands, TLS, authentication, rate limiting, availability and eviction semantics before migration; no drop-in compatibility is assumed. |
| Events and jobs | Retain RabbitMQ and its existing exchanges, quorum queues, bindings, retries and dead-letter topology until an independently tested migration. Azure Service Bus is a candidate for selected integration boundaries, not a drop-in replacement; the bridge requirements below are unimplemented. |
| Objects and media | Azure Blob Storage is a candidate for quarantine, private and public objects and recordings; it does not directly implement the S3 API used today. An explicitly reviewed adapter or compatible storage layer must preserve upload authorization, signed URLs, isolation, malware scanning, lifecycle and processing. Review LiveKit ingress/egress storage compatibility. [Microsoft discussion of S3 compatibility](https://learn.microsoft.com/en-us/answers/questions/1183760/s3-api-support-over-azure-blob-storage). |
| Live video | Keep LiveKit or a compatible managed provider for WebRTC, RTMP/WHIP ingest and recording; assess VM or Kubernetes networking including UDP, capacity and regional availability. Front Door and Container Apps HTTP/TCP ingress do not replace the media plane. Encoding and replay pipelines need separate design and testing. |
| Moderation | Azure AI Content Safety text and image APIs are candidates for the existing intelligence/trust decision pipeline, with calibrated thresholds, timeouts, fallback and human review. They are not a complete live-video/audio solution or a CSAM detector. Do not send personal E2EE plaintext or keys to the service; preserve the existing ciphertext boundary. Review region, retention, privacy, pricing and language coverage. [Content Safety overview](https://learn.microsoft.com/en-us/azure/ai-services/content-safety/overview). |
| Secrets and identity | Azure Key Vault plus separately scoped managed identities are candidates for application secrets and access. GitHub OIDC is a separate deployment identity; the foundation identity has no roles or federation. |
| Observability | Azure Monitor, Application Insights and Log Analytics are candidates for existing OpenTelemetry traces, logs and metrics; verify OTLP ingestion, sampling, cardinality, alerting, retention, sensitive-data filtering and cost. |
| Notifications and external providers | Evaluate Azure Communication Services for email only after sender identity, deliverability and feedback integration review. Expo push, Apple/Google IAP, payment, identity verification and other external integrations still require their existing providers and approval; no provider parity is implied. |

## RabbitMQ / Service Bus bridge design gate

Service Bus uses AMQP 1.0; existing RabbitMQ clients/topology must not be pointed at it as though it were the same protocol or broker. A purpose-built bridge would consume a designated RabbitMQ queue, translate an explicitly versioned allowlist of event envelopes and routing keys to Service Bus queues/topics, and acknowledge RabbitMQ only after a successful Service Bus send. Reverse direction, if required, needs a separate loop-safe mapping. Preserve event IDs, schema versions and relevant metadata; define ordering, TTL, size, authentication, TLS and authorization per direction.

A send followed by an acknowledgement is not atomic across brokers: crashes can duplicate deliveries. Require idempotent consumers, bounded retries/backoff, poison-message dead letters, monitoring and controlled replay; test crashes, duplicate and reordered messages, unavailable brokers, malformed events and deployment rollback. Never route financial events or switch an existing consumer until its contract, ordering and reconciliation are reviewed and verified. See [Service Bus AMQP](https://learn.microsoft.com/en-us/azure/service-bus-messaging/service-bus-amqp-protocol-guide) and the existing [event topology](events.md).

## Approval and validation gates

Select subscription, tenant and region after checking each candidate's regional availability, legal/data residency, cost and quotas. Review threat model, network and origin access, infrastructure state, disaster recovery and ownership. Before any Azure plan or apply, satisfy the separate [foundation deployment gates](../../infra/azure/README.md). Implement and test each adapter and workload in isolation; a Terraform validation run proves configuration structure only, not connectivity, compatibility or security.
