import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { dispatchMockApiRequest } from "@/mocks/dispatch.mock";
import type { ChatSettings } from "@/types";

const send = (method: string, body?: unknown) => dispatchMockApiRequest(
  method,
  "/api/v1/chat/settings",
  new URLSearchParams(),
  body === undefined ? null : new TextEncoder().encode(JSON.stringify(body)),
);

describe("chat settings mock", () => {
  it("round-trips comment audience without changing the other chat preferences", async () => {
    const before = await send("GET") as ChatSettings;
    const saved = await send("PATCH", { commentAudience: "mentioned" }) as ChatSettings;

    assert.equal(saved.commentAudience, "mentioned");
    assert.equal(saved.messageRequestsFrom, before.messageRequestsFrom);
    assert.equal(saved.preventDirectGroupAdds, before.preventDirectGroupAdds);
    assert.deepEqual(saved.notifications, before.notifications);
    assert.equal((await send("GET") as ChatSettings).commentAudience, "mentioned");

    await send("PATCH", { commentAudience: before.commentAudience });
  });

  it("rejects unsupported comment audience values", async () => {
    await assert.rejects(send("PATCH", { commentAudience: "strangers" }), { status: 400, code: "VALIDATION_FAILED" });
  });
});
