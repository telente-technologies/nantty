import { schema } from "@nantty/fastify-platform";

import type { Handler } from "../../../types/handlerContext.type.js";
import type { RouteFactory } from "../../../utils/route.util.js";

type MuteHandler = Handler<{ readonly ownerId: string; readonly targetId: string; readonly muted: boolean }, void>;
type ListHandler = Handler<{ readonly ownerId: string; readonly targetId?: string }, readonly { readonly id: string; readonly name: string; readonly containsTarget: boolean }[]>;
type CreateListHandler = Handler<{ readonly ownerId: string; readonly name: string }, { readonly id: string; readonly name: string; readonly containsTarget: false }>;
type MemberHandler = Handler<{ readonly ownerId: string; readonly listId: string; readonly accountId: string; readonly add: boolean }, void>;

export interface AccountControlsHandlers {
  readonly getMuteStatus: Handler<{ readonly ownerId: string; readonly targetId: string }, { readonly muted: boolean }>;
  readonly setMute: MuteHandler;
  readonly list: ListHandler;
  readonly createList: CreateListHandler;
  readonly setMember: MemberHandler;
}

const accountParams = schema.object({ userId: schema.string().uuid() });
const listParams = schema.object({ listId: schema.string().uuid(), accountId: schema.string().uuid() });
const targetQuery = schema.object({ targetUserId: schema.string().uuid().optional() });
const createBody = schema.object({ name: schema.string().trim().min(1).max(48) });

export function createAccountControlsController(route: RouteFactory, handlers: AccountControlsHandlers) {
  return {
    getMuteStatus: route({ authentication: "required", params: accountParams }, ({ principal, params }) =>
      handlers.getMuteStatus({ ownerId: principal.accountId, targetId: params.userId })),
    mute: route({ authentication: "required", params: accountParams }, ({ principal, params }) =>
      handlers.setMute({ ownerId: principal.accountId, targetId: params.userId, muted: true })),
    unmute: route({ authentication: "required", params: accountParams }, ({ principal, params }) =>
      handlers.setMute({ ownerId: principal.accountId, targetId: params.userId, muted: false })),
    list: route({ authentication: "required", query: targetQuery }, ({ principal, query }) =>
      handlers.list({ ownerId: principal.accountId, targetId: query.targetUserId })),
    createList: route({ authentication: "required", body: createBody }, ({ principal, body }) =>
      handlers.createList({ ownerId: principal.accountId, name: body.name })),
    addMember: route({ authentication: "required", params: listParams }, ({ principal, params }) =>
      handlers.setMember({ ownerId: principal.accountId, listId: params.listId, accountId: params.accountId, add: true })),
    removeMember: route({ authentication: "required", params: listParams }, ({ principal, params }) =>
      handlers.setMember({ ownerId: principal.accountId, listId: params.listId, accountId: params.accountId, add: false })),
  };
}
