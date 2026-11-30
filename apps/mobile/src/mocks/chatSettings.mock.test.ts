import { ApiError } from "@/errors/api.error";
import { chatSettingsState, updateChatSettingsState } from "@/mocks/chatInboxState.mock";
import type { ChatSettings } from "@/types";

describe("mobile chat settings mock", () => {
  it("updates comment audience without changing message-request or notification preferences", () => {
    const before: ChatSettings = {
      ...chatSettingsState,
      notifications: { ...chatSettingsState.notifications },
    };
    const saved = updateChatSettingsState({ commentAudience: "mentioned" });

    expect(saved.commentAudience).toBe("mentioned");
    expect(saved.messageRequestsFrom).toBe(before.messageRequestsFrom);
    expect(saved.preventDirectGroupAdds).toBe(before.preventDirectGroupAdds);
    expect(saved.notifications).toEqual(before.notifications);
    expect(chatSettingsState.commentAudience).toBe("mentioned");

    updateChatSettingsState({ commentAudience: before.commentAudience });
  });

  it("rejects unsupported comment audience values", () => {
    expect(() => updateChatSettingsState({ commentAudience: "strangers" as ChatSettings["commentAudience"] })).toThrow(ApiError);
  });
});
