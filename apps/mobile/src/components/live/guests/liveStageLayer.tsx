import { useState } from "react";
import { StyleSheet, useWindowDimensions, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import type { LiveSessionDetails } from "@/types";

import { LiveGuestsSheet } from "./liveGuestsSheet";
import { LiveStageControlRail } from "./liveStageControlRail";
import type { LiveMedia } from "../media/liveMedia.hook";
import { LiveStageGrid } from "./liveStageGrid";
import type { LiveStageController } from "./liveStage.hook";
import { LiveStageInvitePrompt } from "./liveStageInvitePrompt";
import { buildAudienceStageRailButtons, buildHostStageRailButtons } from "./liveStageRailButtons.util";
import { stageGridHeightForWidth } from "./stageGridLayout.util";

const HEADER_CLEARANCE = 64;
const GRID_MAXIMUM_SCREEN_SHARE = 0.52;
const STAGE_BACKDROP_COLOR = "#14121C";

export interface LiveStageLayerProps {
  readonly liveId: string;
  readonly session: LiveSessionDetails;
  readonly controller: LiveStageController;
  readonly isCameraPermissionGranted: boolean;
  readonly isPlaybackAllowed: boolean;
  readonly media?: LiveMedia;
}

export function LiveStageLayer({ liveId, session, controller, isCameraPermissionGranted, isPlaybackAllowed, media }: LiveStageLayerProps) {
  const insets = useSafeAreaInsets();
  const window = useWindowDimensions();
  const [isGuestsSheetOpen, setIsGuestsSheetOpen] = useState(false);
  const stage = controller.stage;
  if (!stage) return null;

  const isHostView = stage.myRole === "host";
  const gridTop = insets.top + HEADER_CLEARANCE;
  const gridHeight = stageGridHeightForWidth(stage.streamers.length, window.width, window.height * GRID_MAXIMUM_SCREEN_SHARE);
  const belowGridTop = controller.isMultiGuestLayout ? gridTop + gridHeight + 10 : gridTop + 40;

  const pressStreamerTile = () => {
    if (isHostView) return setIsGuestsSheetOpen(true);
  };

  const railButtons = isHostView
    ? buildHostStageRailButtons(stage, () => setIsGuestsSheetOpen(true))
    : buildAudienceStageRailButtons(stage, controller);

  return (
    <View style={StyleSheet.absoluteFill} pointerEvents="box-none">
      {controller.isMultiGuestLayout ? (
        <>
          <View style={[StyleSheet.absoluteFill, styles.backdrop]} pointerEvents="none" />
          <View style={[styles.gridWrap, { top: gridTop }]} pointerEvents="box-none">
            <LiveStageGrid
              stage={stage}
              session={session}
              signedInUserId={controller.signedInUserId}
              maximumHeight={window.height * GRID_MAXIMUM_SCREEN_SHARE}
              isCameraPermissionGranted={isCameraPermissionGranted}
              isPlaybackAllowed={isPlaybackAllowed}
              media={media}
              tilePressHint={isHostView ? "Opens guest controls" : ""}
              onPressStreamer={pressStreamerTile}
              onPressEmptySeat={isHostView ? () => setIsGuestsSheetOpen(true) : undefined}
            />
          </View>
        </>
      ) : null}
      <View style={[styles.rail, { top: belowGridTop }]} pointerEvents="box-none">
        <LiveStageControlRail buttons={railButtons} />
      </View>
      {isHostView ? (
        <LiveGuestsSheet liveId={liveId} visible={isGuestsSheetOpen} controller={controller} onClose={() => setIsGuestsSheetOpen(false)} />
      ) : (
        <>
          <LiveStageInvitePrompt
            invite={stage.invitationForMe}
            host={session.host}
            isResponding={controller.isActionPending}
            onAccept={controller.acceptStageInvitation}
            onDecline={controller.declineStageInvitation}
          />
        </>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  backdrop: { backgroundColor: STAGE_BACKDROP_COLOR },
  gridWrap: { position: "absolute", left: 0, right: 0 },
  rail: { position: "absolute", right: 12 },
});
