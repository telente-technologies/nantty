import { createRequestContext, createRouter } from "@nantty/fastify-platform";
import { describe, expect, it, vi } from "vitest";

import { createAccountControlsController, type AccountControlsHandlers } from "../../src/modules/accountControls/controllers/accountControls.controller.js";
import { registerAccountControlsRoutes } from "../../src/modules/accountControls/routes/accountControls.routes.js";
import { createRouteFactory } from "../../src/utils/route.util.js";

const accountId = "01a12b3d-d5cc-7e11-bc61-000000000001";
const targetId = "01a12b3d-d5cc-7e11-bc61-000000000002";
const route = createRouteFactory({ run: async (_request, execute) => ({ ...(await execute()), replayed: false }) });

function makeRouter() {
  const handlers: AccountControlsHandlers = {
    getMuteStatus: vi.fn(async () => ({ muted: false })),
    setMute: vi.fn(async () => undefined),
    list: vi.fn(async () => [{ id: "01a12b3d-d5cc-7e11-bc61-000000000003", name: "Close friends", containsTarget: false }]),
    createList: vi.fn(async ({ name }) => ({ id: "01a12b3d-d5cc-7e11-bc61-000000000003", name, containsTarget: false as const })),
    setMember: vi.fn(async () => undefined),
  };
  const router = createRouter({});
  registerAccountControlsRoutes(router, createAccountControlsController(route, handlers));
  return { router, handlers };
}

async function dispatch(router: ReturnType<typeof createRouter>, method: string, path: string, body?: unknown, auth = true) {
  return router.dispatch(createRequestContext({ method: method as never, path, url: path, headers: auth ? { "x-nantty-account-id": accountId } : {}, ...(body === undefined ? {} : { body }) }));
}

describe("account controls API routes", () => {
  it("requires authentication for mute and List controls", async () => {
    const { router, handlers } = makeRouter();
    expect((await dispatch(router, "GET", `/api/v1/users/${targetId}/mute`, undefined, false)).response.status).toBe(401);
    expect((await dispatch(router, "POST", "/api/v1/users/me/lists", { name: "Friends" }, false)).response.status).toBe(401);
    expect(handlers.getMuteStatus).not.toHaveBeenCalled();
    expect(handlers.createList).not.toHaveBeenCalled();
  });

  it("validates account ids and list names before calling handlers", async () => {
    const { router, handlers } = makeRouter();
    expect((await dispatch(router, "PUT", "/api/v1/users/not-a-uuid/mute")).response.status).toBe(400);
    expect((await dispatch(router, "POST", "/api/v1/users/me/lists", { name: "   " })).response.status).toBe(400);
    expect((await dispatch(router, "POST", "/api/v1/users/me/lists", { name: "x".repeat(49) })).response.status).toBe(400);
    expect(handlers.setMute).not.toHaveBeenCalled();
    expect(handlers.createList).not.toHaveBeenCalled();
  });

  it("scopes account status and List changes to the authenticated owner", async () => {
    const { router, handlers } = makeRouter();
    expect((await dispatch(router, "GET", `/api/v1/users/${targetId}/mute`)).response.status).toBe(200);
    expect(handlers.getMuteStatus).toHaveBeenCalledWith({ ownerId: accountId, targetId });
    expect((await dispatch(router, "GET", `/api/v1/users/me/lists?targetUserId=${targetId}`)).response.status).toBe(200);
    expect(handlers.list).toHaveBeenCalledWith({ ownerId: accountId, targetId });
    expect((await dispatch(router, "PUT", `/api/v1/users/me/lists/01a12b3d-d5cc-7e11-bc61-000000000003/members/${targetId}`)).response.status).toBe(204);
    expect(handlers.setMember).toHaveBeenCalledWith({ ownerId: accountId, listId: "01a12b3d-d5cc-7e11-bc61-000000000003", accountId: targetId, add: true });
  });
});
