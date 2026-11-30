import type { ChatNotificationSettings, MessageRequestAudience } from "../../models/chatSettings.model.js";

export interface UpdateChatSettingsCommand {
  readonly accountId: string;
  readonly messageRequestsFrom: MessageRequestAudience | undefined;
  readonly commentAudience: "everyone" | "following" | "followers" | "mentioned" | "off" | undefined;
  readonly preventDirectGroupAdds: boolean | undefined;
  readonly notifications: Partial<ChatNotificationSettings> | undefined;
  readonly timezone: string | undefined;
}
