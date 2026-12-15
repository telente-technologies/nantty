import { appendDomainEventsToOutbox } from "../../../../events/outbox.event.js";
import { forbidden } from "../../../../errors/social.error.js";
import { conversationUpdatedEvent } from "../../../messages/services/chatRealtimeEvents.service.js";
import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import type { ConversationMemberView } from "../../models/conversation.model.js";
import { conversationRepository } from "../../repositories/conversation.repository.js";
import { requireConversationMember, requireGroupAdmin } from "../../services/conversationAccess.service.js";
import { listMemberViews, resolveAddableMemberIds } from "../../services/groupMembers.service.js";
import { requireDirectGroupAddsAllowed } from "../../services/directGroupAddPolicy.service.js";
import { requireUnblockedGroup } from "../../services/groupBlockPolicy.service.js";
import type { AddGroupMembersCommand } from "./addGroupMembers.command.js";

export function createAddGroupMembersHandler(context: HandlerContext): Handler<AddGroupMembersCommand, ConversationMemberView[]> {
  return async ({ actorId, conversationId, userIds }) => {
    const access = await requireConversationMember(context.database.client, conversationId, actorId);
    if (access.conversation.kind !== "group") throw forbidden("NOT_A_GROUP", "This action is for groups.");
    requireGroupAdmin(access);
    const addable = await resolveAddableMemberIds(context, actorId, userIds, access.conversation.members.map((member) => member.accountId));
    await context.database.transaction(async (transaction) => {
      const current = await requireConversationMember(transaction, conversationId, actorId);
      if (current.conversation.kind !== "group") throw forbidden("NOT_A_GROUP", "This action is for groups.");
      requireGroupAdmin(current);
      const currentIds = current.conversation.members.map((member) => member.accountId);
      const additions = await resolveAddableMemberIds(context, actorId, addable, currentIds);
      await requireDirectGroupAddsAllowed(transaction, additions);
      if (additions.length > 0) await requireUnblockedGroup(transaction, [...currentIds, ...additions], "GROUP_MEMBERS_BLOCKED");
      for (const accountId of additions) await conversationRepository.upsertMember(transaction, conversationId, accountId, "member", "chats");
      if (additions.length > 0) await appendDomainEventsToOutbox(transaction, [conversationUpdatedEvent(conversationId, { membersAdded: additions }, context.clock.now(), { memberIds: [...currentIds, ...additions] })]);
    });
    return listMemberViews(context, conversationId);
  };
}
