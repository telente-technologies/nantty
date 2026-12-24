import { randomUUID } from "node:crypto";

import type { EmailSender, OutgoingEmail } from "../interfaces/emailSender.interface.js";

const apiVersion = "2025-09-01";
const uuid = /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i;

export interface AzureEmailOptions {
  readonly endpoint: string;
  readonly clientId: string;
  readonly fromAddress: string;
  readonly identityEndpoint?: string;
  readonly identityHeader?: string;
  readonly fetcher?: typeof fetch;
  readonly sleep?: (milliseconds: number) => Promise<void>;
}

export function validAzureEmailEndpoint(value: string): boolean {
  try {
    const url = new URL(value);
    return url.protocol === "https:" && /^[a-z0-9-]+(?:\.[a-z0-9-]+)?\.communication\.azure\.com$/.test(url.hostname)
      && !url.username && !url.password && !url.port && url.pathname === "/" && !url.search && !url.hash;
  } catch {
    return false;
  }
}

export class AzureEmailSender implements EmailSender {
  private readonly fetcher: typeof fetch;
  private readonly sleep: (milliseconds: number) => Promise<void>;
  private token: { value: string; expiresAt: number } | undefined;

  public constructor(private readonly options: AzureEmailOptions) {
    if (!validAzureEmailEndpoint(options.endpoint) || !uuid.test(options.clientId)) {
      throw new Error("Invalid Azure email configuration");
    }
    this.fetcher = options.fetcher ?? fetch;
    this.sleep = options.sleep ?? ((ms) => new Promise((resolve) => setTimeout(resolve, ms)));
  }

  private async accessToken(): Promise<string> {
    if (this.token !== undefined && this.token.expiresAt > Date.now() + 60_000) return this.token.value;
    const endpoint = this.options.identityEndpoint ?? process.env["IDENTITY_ENDPOINT"];
    const header = this.options.identityHeader ?? process.env["IDENTITY_HEADER"];
    if (!endpoint || !header) throw new Error("Azure managed identity is unavailable");
    const url = new URL(endpoint);
    if (url.protocol !== "http:" || !["localhost", "127.0.0.1", "[::1]"].includes(url.hostname)
        || url.username || url.password || url.hash) throw new Error("Invalid managed identity endpoint");
    url.searchParams.set("api-version", "2019-08-01");
    url.searchParams.set("resource", "https://communication.azure.com");
    url.searchParams.set("client_id", this.options.clientId);
    const response = await this.fetcher(url, {
      headers: { "X-IDENTITY-HEADER": header }, redirect: "error", signal: AbortSignal.timeout(10_000),
    });
    if (!response.ok) throw new Error("Azure managed identity token request failed");
    const body: unknown = await response.json();
    if (typeof body !== "object" || body === null || !("access_token" in body)
        || typeof body.access_token !== "string" || !body.access_token) throw new Error("Invalid managed identity token response");
    const expires = "expires_on" in body ? Number(body.expires_on) * 1000 : 0;
    this.token = { value: body.access_token, expiresAt: Number.isFinite(expires) ? expires : 0 };
    return body.access_token;
  }

  public async send(email: OutgoingEmail): Promise<{ readonly messageId: string }> {
    if (email.tags?.["kind"] === "marketing") {
      throw new Error("Azure email marketing requires verified delivery feedback integration");
    }
    const operationId = email.operationId ?? randomUUID();
    if (!uuid.test(operationId)) throw new Error("Invalid email operation ID");
    const token = await this.accessToken();
    const endpoint = this.options.endpoint.replace(/\/$/, "");
    const headers = { Authorization: `Bearer ${token}`, "Content-Type": "application/json" };
    const operationUrl = `${endpoint}/emails/operations/${operationId}?api-version=${apiVersion}`;
    if (!email.recoverOnly) {
      const response = await this.fetcher(`${endpoint}/emails:send?api-version=${apiVersion}`, {
        method: "POST", headers: { ...headers, "Operation-Id": operationId },
        body: JSON.stringify({
          senderAddress: email.from ?? this.options.fromAddress,
          recipients: { to: [{ address: email.to }] },
          content: { subject: email.subject, plainText: email.text, html: email.html },
          ...(email.replyTo === undefined ? {} : { replyTo: [{ address: email.replyTo }] }),
          ...(email.headers === undefined ? {} : { headers: email.headers }),
          userEngagementTrackingDisabled: true,
        }),
        redirect: "error", signal: AbortSignal.timeout(15_000),
      });
      if (response.status !== 202) throw new Error("Azure email submission failed");
    }
    for (let attempt = 0; attempt < 12; attempt++) {
      const response = await this.fetcher(operationUrl, {
        headers, redirect: "error", signal: AbortSignal.timeout(10_000),
      });
      if (!response.ok) throw new Error("Azure email operation could not be confirmed");
      const body: unknown = await response.json();
      if (typeof body !== "object" || body === null || !("status" in body)) throw new Error("Invalid Azure email operation");
      if (body.status === "Succeeded") return { messageId: operationId };
      if (body.status === "Failed" || body.status === "Canceled") throw new Error("Azure email operation failed");
      if (body.status !== "Running" && body.status !== "NotStarted") throw new Error("Unknown Azure email operation status");
      const retry = Number(response.headers.get("retry-after") ?? "2");
      await this.sleep(Number.isFinite(retry) ? Math.max(1, Math.min(5, retry)) * 1000 : 2000);
    }
    throw new Error("Azure email operation could not be confirmed");
  }
}
