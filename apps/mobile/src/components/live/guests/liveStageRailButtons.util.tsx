import type { LiveStage } from "@/types/liveStage.type";

import type { LiveStageRailButton } from "./liveStageControlRail";
import type { LiveStageController } from "./liveStage.hook";
import { Camera24Icon, Hand24Icon, Microphone24Icon, MicrophoneSlash24Icon, PhoneDisconnect24Icon, Users24Icon, VideoCamera24Icon } from "@/components/icons";
import { liveGlass } from "../liveSurface.constant";
import { showAlertWithButtons } from "@/utils/crossPlatformAlert.util";

const RAIL_INK = liveGlass.ink;

const confirmLeavingStage = (controller: LiveStageController) => showAlertWithButtons("Leave the stage?", "You'll leave as a guest. The host's live will continue.", [
  { text: "Stay", style: "cancel" },
  { text: "Leave stage", style: "destructive", onPress: controller.leaveStage },
], { intent: "stop" });

export function buildHostStageRailButtons(
  stage: LiveStage,
  openGuests: () => void,
): LiveStageRailButton[] {
  return [{ key: "guests", glyph: <Users24Icon size={20} color={RAIL_INK} />, label: "Guests", badgeCount: stage.joinRequests.length, onPress: openGuests }];
}

export function buildAudienceStageRailButtons(stage: LiveStage, controller: LiveStageController): LiveStageRailButton[] {
  const me = stage.streamers.find((streamer) => streamer.user.id === controller.signedInUserId);
  if (stage.myRole === "guest" && me) {
    return [
      { key: "mic", glyph: me.audioMuted ? <MicrophoneSlash24Icon size={20} color={RAIL_INK} /> : <Microphone24Icon size={20} color={RAIL_INK} />, label: me.audioMuted ? "Unmute" : "Mute", onPress: () => controller.setStreamerAudioMuted("me", !me.audioMuted) },
      { key: "camera", glyph: me.videoMuted ? <Camera24Icon size={20} color={RAIL_INK} /> : <VideoCamera24Icon size={20} color={RAIL_INK} />, label: me.videoMuted ? "Cam on" : "Cam off", onPress: () => controller.setStreamerVideoMuted("me", !me.videoMuted) },
      { key: "leave", glyph: <PhoneDisconnect24Icon size={20} color={RAIL_INK} />, label: "Leave stage", onPress: () => confirmLeavingStage(controller) },
    ];
  }
  const isRequestPending = stage.myJoinRequest?.state === "pending";
  return [
    {
      key: "join",
      glyph: <Hand24Icon size={20} color={RAIL_INK} />,
      label: isRequestPending ? "Requested" : "Join",
      isDisabled: isRequestPending || controller.isActionPending,
      onPress: controller.requestToJoinStage,
    },
  ];
}
