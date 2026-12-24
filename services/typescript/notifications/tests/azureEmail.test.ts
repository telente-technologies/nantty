import { describe, expect, it, vi } from "vitest";

import { AzureEmailSender, validAzureEmailEndpoint } from "../src/integrations/azureEmail.integration.js";

const id = "12345678-1234-1234-1234-123456789abc";
const options = {
  endpoint: "https://mail.communication.azure.com",
  clientId: id,
  fromAddress: "sender@example.test",
  identityEndpoint: "http://127.0.0.1:42356/identity",
  identityHeader: "local-identity-header",
  sleep: async () => undefined,
};
const email = { to: "recipient@example.test", subject: "Hello", html: "<p>Hello</p>", text: "Hello", operationId: id };
const json = (body: unknown) => new Response(JSON.stringify(body), { status: 200 });

describe("Azure email delivery", () => {
  it("only accepts Azure Communication Services HTTPS endpoints", () => {
    expect(validAzureEmailEndpoint(options.endpoint)).toBe(true);
    for (const endpoint of ["http://mail.communication.azure.com", "https://mail.communication.azure.com.attacker.test", "https://user@mail.communication.azure.com", "https://mail.communication.azure.com:8443"]) {
      expect(validAzureEmailEndpoint(endpoint)).toBe(false);
    }
  });

  it("uses managed identity and confirms the operation before reporting submission", async () => {
    const fetcher = vi.fn()
      .mockResolvedValueOnce(json({ access_token: "token", expires_on: Math.floor(Date.now() / 1000) + 3600 }))
      .mockResolvedValueOnce(new Response(null, { status: 202 }))
      .mockResolvedValueOnce(json({ status: "Running" }))
      .mockResolvedValueOnce(json({ status: "Succeeded" }));
    const sender = new AzureEmailSender({ ...options, fetcher: fetcher as typeof fetch });
    await expect(sender.send(email)).resolves.toEqual({ messageId: id });
    const identity = new URL(String(fetcher.mock.calls[0]?.[0]));
    expect(identity.searchParams.get("resource")).toBe("https://communication.azure.com");
    expect(identity.searchParams.get("client_id")).toBe(id);
    expect(fetcher.mock.calls[1]?.[1]).toMatchObject({ method: "POST", headers: { Authorization: "Bearer token", "Operation-Id": id }, redirect: "error" });
    expect(JSON.parse(fetcher.mock.calls[1]?.[1].body)).toMatchObject({ senderAddress: options.fromAddress, recipients: { to: [{ address: email.to }] } });
    expect(String(fetcher.mock.calls[3]?.[0])).toContain(`/emails/operations/${id}`);
  });

  it("recovers an existing operation without submitting a duplicate", async () => {
    const fetcher = vi.fn()
      .mockResolvedValueOnce(json({ access_token: "token" }))
      .mockResolvedValueOnce(json({ status: "Succeeded" }));
    const sender = new AzureEmailSender({ ...options, fetcher: fetcher as typeof fetch });
    await expect(sender.send({ ...email, recoverOnly: true })).resolves.toEqual({ messageId: id });
    expect(fetcher).toHaveBeenCalledTimes(2);
    expect(String(fetcher.mock.calls[1]?.[0])).toContain("/emails/operations/");
  });

  it("fails closed for failed operations, unsafe identity endpoints and marketing", async () => {
    const fetcher = vi.fn()
      .mockResolvedValueOnce(json({ access_token: "token" }))
      .mockResolvedValueOnce(json({ status: "Failed" }));
    const sender = new AzureEmailSender({ ...options, fetcher: fetcher as typeof fetch });
    await expect(sender.send({ ...email, recoverOnly: true })).rejects.toThrow(/operation failed/);
    const unsafe = new AzureEmailSender({ ...options, identityEndpoint: "http://attacker.test", fetcher: fetcher as typeof fetch });
    await expect(unsafe.send(email)).rejects.toThrow(/Invalid managed identity endpoint/);
    await expect(sender.send({ ...email, tags: { kind: "marketing" } })).rejects.toThrow(/marketing requires/);
    expect(fetcher).toHaveBeenCalledTimes(2);
  });
});
