import type { HttpRouter } from "@nantty/fastify-platform";
import { badRequest, conflict, notFound } from "../../errors/social.error.js";
import type { HandlerContext } from "../../types/handlerContext.type.js";
import type { RouteFactory } from "../../utils/route.util.js";
import { createAccountControlsController } from "./controllers/accountControls.controller.js";
import { accountControlsRepository } from "./repositories/accountControls.repository.js";
import { registerAccountControlsRoutes } from "./routes/accountControls.routes.js";
import { commentRankingRepository } from "../comments/repositories/commentRanking.repository.js";

export function mountAccountControlsModule(router: HttpRouter, route: RouteFactory, context: HandlerContext): void {
  registerAccountControlsRoutes(router, createAccountControlsController(route, {
    getMuteStatus: async ({ ownerId, targetId }) => ({ muted: await accountControlsRepository.isMuted(context.database.client, ownerId, targetId) }),
    setMute: async ({ ownerId, targetId, muted }) => {
      if (ownerId === targetId) throw badRequest("CANNOT_MUTE_SELF", "You cannot mute your own account.");
      if ((await context.directory.findMentionTargetStatuses([targetId])).get(targetId)?.status !== "active") throw notFound("ACCOUNT_NOT_FOUND", "Account not found.");
      await context.database.transaction(async (transaction) => {
        if (muted) await accountControlsRepository.setMuted(transaction, ownerId, targetId);
        else await accountControlsRepository.unsetMuted(transaction, ownerId, targetId);
        await commentRankingRepository.invalidateViewerSnapshots(transaction, [ownerId]);
      });
    },
    list: async ({ ownerId, targetId }) => {
      if (targetId !== undefined && targetId === ownerId) throw badRequest("INVALID_LIST_MEMBER", "You cannot add yourself to a list.");
      const lists = await accountControlsRepository.listForOwner(context.database.client, ownerId);
      return lists.map((list) => ({ id: list.id, name: list.name, containsTarget: targetId !== undefined && list.members.some((member) => member.accountId === targetId) }));
    },
    createList: async ({ ownerId, name }) => {
      const normalized = name.trim();
      if (!normalized) throw badRequest("INVALID_LIST_NAME", "List name is required.");
      const nameKey = normalized.toLocaleLowerCase("en-US");
      if (await accountControlsRepository.findListByName(context.database.client, ownerId, nameKey)) throw conflict("LIST_NAME_TAKEN", "You already have a list with that name.");
      try {
        const created = await accountControlsRepository.createList(context.database.client, ownerId, normalized, nameKey);
        return { id: created.id, name: created.name, containsTarget: false as const };
      } catch (error) {
        if (typeof error === "object" && error !== null && "code" in error && error.code === "P2002") throw conflict("LIST_NAME_TAKEN", "You already have a list with that name.");
        throw error;
      }
    },
    setMember: async ({ ownerId, listId, accountId, add }) => {
      if (ownerId === accountId) throw badRequest("INVALID_LIST_MEMBER", "You cannot add yourself to a list.");
      if (add && (await context.directory.findMentionTargetStatuses([accountId])).get(accountId)?.status !== "active") throw notFound("ACCOUNT_NOT_FOUND", "Account not found.");
      const found = add
        ? await accountControlsRepository.addListMember(context.database.client, ownerId, listId, accountId)
        : await accountControlsRepository.removeListMember(context.database.client, ownerId, listId, accountId);
      if (!found) throw notFound("LIST_NOT_FOUND", "List not found.");
    },
  }));
}
