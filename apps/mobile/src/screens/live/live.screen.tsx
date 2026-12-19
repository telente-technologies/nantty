import { useIsFocused } from "@react-navigation/native";
import { useCameraPermissions } from "expo-camera";
import { useCallback, useEffect, useRef, useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { rememberSaleAttribution } from "@/store/saleAttribution.store";
import { useShareToChat } from "@/components/chatSafety/shareToChat.hook";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { BrandLoader } from "@/components/ui/brandLoader";
import { ErrorState } from "@/components/ui/errorState";
import { Header } from "@/components/ui/header";

import { DotsThreeVertical24Icon, MagnifyingGlass24Icon, PaperPlaneTilt24Icon, Warning20Icon } from "@/components/icons";
import { JoinLiveCard } from "@/components/live/joinLiveCard";
import { describeLiveAccessLock } from "@/utils/liveAccessLock.util";
import { TipSheet } from "@/components/coins/tipSheet";
import { LikeBurst } from "@/components/clips/likeBurst";
import { LiveCommentBar } from "@/components/live/liveCommentBar";
import { sendLiveCommentWithAuth } from "@/components/live/liveCommentSend.util";
import { KeyboardSpacer } from "@/components/ui/keyboardSpacer";
import { LiveCommentsFeed } from "@/components/live/liveCommentsFeed";
import { LiveHeader } from "@/components/live/liveHeader";
import { LiveProductsSheet } from "@/components/live/liveProductsSheet";
import { LivePinProductsSheet } from "@/components/live/livePinProductsSheet";
import { useLiveEngagementPoints } from "@/components/live/points/liveNanttyPoints.hook";
import { LiveReactionRail } from "@/components/live/liveReactionRail";
import { useLiveSessionWithActions } from "@/components/live/liveSession.hook";
import { useLiveViewerPresence } from "@/components/live/liveViewerPresence.hook";
import { useGuestLiveExitConfirmation } from "@/components/live/useGuestLiveExitConfirmation.hook";
import { useLiveHostConnection } from "@/components/live/liveHostConnection.hook";
import { LiveHostStatusBanner } from "@/components/live/liveHostStatusBanner";
import { LiveCoinSupportControl } from "@/components/live/liveCoinSupportControl";
import { pickLiveHostNotice } from "@/services/live/liveMediaPolicy.util";
import { useLiveMedia } from "@/components/live/media/liveMedia.hook";
import { LiveEndSheet } from "@/components/live/liveEndSheet";
import { LiveBackgroundSheet } from "@/components/live/liveBackgroundSheet";
import { useLiveCameraBackground } from "@/components/live/media/liveCameraBackground.hook";
import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { LiveHostControls } from "@/components/live/media/liveHostControls";
import { LiveViewerMediaControls } from "@/components/live/media/liveKitStage";
import { ShareLiveSheet } from "@/components/live/shareLiveSheet";
import { doesLiveStageShowVideo, LiveVideoStage } from "@/components/live/liveVideoStage";
import { useLiveStageWithActions } from "@/components/live/guests/liveStage.hook";
import { LiveStageLayer } from "@/components/live/guests/liveStageLayer";
import { LiveReportSheet, type LiveReportTarget } from "@/components/live/safety/liveReportSheet";
import { useLiveSafety } from "@/components/live/safety/liveSafety.hook";
import { LiveSafetyAppealSheet } from "@/components/live/safety/liveSafetyAppealSheet";
import { LiveSafetyHostBanner } from "@/components/live/safety/liveSafetyHostBanner";
import { LiveSafetyOverlay } from "@/components/live/safety/liveSafetyOverlay";
import { ContentOptionsSheet } from "@/components/moderation/contentOptionsSheet";
import { ReportSheet, type ReportTarget } from "@/components/moderation/reportSheet";
import { openCreatorProgramOrSettings, useCreatorEntry, useCreatorStatus } from "@/hooks/useCreatorStatus.hook";
import type { MainScreenProps } from "@/navigation/navigation.types";
import { liveService } from "@/services/live/live.service";
import { shouldRequireGuestLiveExitConfirmation, shouldRequireLiveExitConfirmation } from "@/utils/liveExitPolicy.util";
import { requireAuthAfterClosingModal, requireAuthThen } from "@/utils/requireAuth.util";
import { makeThemedStyles, useTheme } from "@/theme";
import { webAppLinks } from "@/config/webAppLinks.config";

const DOUBLE_TAP_WINDOW_MS = 280;

export function LiveScreen({ navigation, route }: MainScreenProps<"Live">) {
  const { liveId, host: isHost = false } = route.params;
  const insets = useSafeAreaInsets();
  const styles = useStyles();
  const { colors } = useTheme();
  const isScreenFocused = useIsFocused();
  const [cameraPermission] = useCameraPermissions();
  const [hasJoined, setHasJoined] = useState(isHost);
  const [reactionsExpanded, setReactionsExpanded] = useState(false);
  const [showShare, setShowShare] = useState(false);
  const { openSendInChat, sendInChatElement } = useShareToChat();
  const [showProducts, setShowProducts] = useState(false);
  const [showTipSheet, setShowTipSheet] = useState(false);
  const [showPinProducts, setShowPinProducts] = useState(false);
  const [showViewerLiveOptions, setShowViewerLiveOptions] = useState(false);
  const [showHostOptions, setShowHostOptions] = useState(false);
  const [showBackgroundSheet, setShowBackgroundSheet] = useState(false);
  const [showEndLive, setShowEndLive] = useState(false);
  const [endingLive, setEndingLive] = useState(false);
  const [endError, setEndError] = useState(false);
  const [liveReportTarget, setLiveReportTarget] = useState<LiveReportTarget | null>(null);
  const [hostReportTarget, setHostReportTarget] = useState<ReportTarget | null>(null);
  const [appealLiveId, setAppealLiveId] = useState<string | null>(null);
  const [hasAppealedHold, setHasAppealedHold] = useState(false);
  const live = useLiveSessionWithActions(liveId, hasJoined);
  const livePoints = useLiveEngagementPoints(liveId, hasJoined && !isHost);
  const liveStage = useLiveStageWithActions(liveId, hasJoined);
  const { canGoLive, isCreatorStatusLoading } = useCreatorStatus();
  const creatorEntry = useCreatorEntry();
  const session = live.session.data;
  const guestStageState = liveStage.stage?.streamers.find((streamer) => streamer.user.id === liveStage.signedInUserId && streamer.role === "guest")?.state;
  useGuestLiveExitConfirmation(shouldRequireGuestLiveExitConfirmation(isHost, hasJoined, liveStage.stage?.myRole, guestStageState, session?.status), navigation.dispatch);
  const liveSafety = useLiveSafety(liveId, session?.safety, isHost, hasJoined && session?.status === "live");
  const refetchSessionRef = useRef(live.session.refetch);
  refetchSessionRef.current = live.session.refetch;
  useLiveViewerPresence(liveId, hasJoined, isHost, liveStage.stage?.myRole === "guest" && session?.status === "live", live.session.refetch);
  const hasLeftForSummary = useRef(false);
  const isEndingLive = useRef(false);
  const endSheetTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => () => { if (endSheetTimer.current) clearTimeout(endSheetTimer.current); }, []);
  const allowNavigationAfterEnd = useRef(false);
  const openLiveSummary = useCallback(() => {
    if (hasLeftForSummary.current) return;
    hasLeftForSummary.current = true;
    allowNavigationAfterEnd.current = true;
    navigation.replace("LiveEnded", { liveId, isHost });
  }, [isHost, liveId, navigation]);
  const hostConnection = useLiveHostConnection(liveId, isHost && session?.status === "live", openLiveSummary);
  const media = useLiveMedia({
    liveId,
    hostId: session?.host.id ?? null,
    isLive: session?.status === "live",
    hasJoined,
    isPublisher: isHost || liveStage.stage?.myRole === "guest",
    onRoomClosed: () => void refetchSessionRef.current(),
  });
  const cameraBackground = useLiveCameraBackground(isHost ? media.host.cameraTrackRef : undefined);
  const hostNotice = isHost
    ? pickLiveHostNotice({
        isHeartbeatReconnecting: hostConnection === "reconnecting",
        mediaMode: media.mode,
        mediaStatus: media.connection.status,
        quality: media.connection.quality,
        wasPausedInBackground: media.host.wasPausedInBackground,
      })
    : null;
  const isHostBlockedFromGoingLive = isHost && !isCreatorStatusLoading && !canGoLive;
  // Coin contributions are a host-controlled opt-in. Do not infer permission
  // from creator status when reading a legacy session without this field.
  const viewerCanDonateCoins = !isHost && session?.coinDonationsEnabled === true;
  const [likeBurstKey, setLikeBurstKey] = useState(0);
  const lastStageTapAt = useRef(0);
  const likeLiveByDoubleTap = () => {
    const now = Date.now();
    if (now - lastStageTapAt.current < DOUBLE_TAP_WINDOW_MS) {
      lastStageTapAt.current = 0;
      setLikeBurstKey((key) => key + 1);
      live.sendReaction("❤️");
      livePoints.awardLikePoints();
      return;
    }
    lastStageTapAt.current = now;
  };

  useEffect(() => {
    if (!isHostBlockedFromGoingLive) return;
    navigation.goBack();
    openCreatorProgramOrSettings(navigation, creatorEntry.route);
  }, [isHostBlockedFromGoingLive, navigation, creatorEntry.route]);

  useEffect(() => {
    if (session?.status === "ended") openLiveSummary();
  });

  const endLiveAsHost = useCallback(() => {
    if (isEndingLive.current) return;
    isEndingLive.current = true;
    setEndingLive(true);
    setEndError(false);
    liveService
      .endLiveSession(liveId)
      .then(() => {
        openLiveSummary();
      }, () => setEndError(true))
      .finally(() => {
        isEndingLive.current = false;
        setEndingLive(false);
      });
  }, [liveId, openLiveSummary]);

  const confirmEndLive = useCallback(() => {
    if (isEndingLive.current) return;
    setEndError(false);
    setShowEndLive(true);
  }, []);

  useEffect(() => {
    if (!shouldRequireLiveExitConfirmation(isHost, session?.status, false)) return;
    return navigation.addListener("beforeRemove", (event) => {
      if (allowNavigationAfterEnd.current) {
        allowNavigationAfterEnd.current = false;
        return;
      }
      event.preventDefault();
      if (!isEndingLive.current) confirmEndLive();
    });
  }, [confirmEndLive, isHost, navigation, session?.status]);

  const openLiveOptions = () => {
    if (isHost) setShowHostOptions(true);
    else setShowViewerLiveOptions(true);
  };

  const openLiveReport = () => setLiveReportTarget({ liveId, liveStartedAt: session?.startedAt ?? null });
  const openHostReport = () => {
    if (session) setHostReportTarget({ targetType: "user", targetId: session.host.id });
  };
  const isSponsoredLive = session != null && (session.liveAdSettings != null || (session.sponsorshipLine?.length ?? 0) > 0);

  useEffect(() => {
    if (!liveSafety.isPaused) setHasAppealedHold(false);
  }, [liveSafety.isPaused]);

  const viewerLiveOptionsSheet = (
    <>
    {sendInChatElement}
    <LiveReportSheet target={liveReportTarget} onClose={() => setLiveReportTarget(null)} />
    <ReportSheet target={hostReportTarget} onClose={() => setHostReportTarget(null)} />
    <ContentOptionsSheet
      onReport={openLiveReport}
      target={
        showViewerLiveOptions && session
          ? { targetType: "live", targetId: liveId, authorId: session.host.id, shareUrl: webAppLinks.live(liveId) }
          : null
      }
      onClose={() => setShowViewerLiveOptions(false)}
      additionalActions={[
        ...(isSponsoredLive
          ? []
          : [
              { label: "Send in chat", icon: <PaperPlaneTilt24Icon />, onPress: () => openSendInChat({ kind: "live", id: liveId }) },
              { label: "Share with people", icon: <PaperPlaneTilt24Icon />, onPress: () => requireAuthAfterClosingModal(() => undefined, () => setShowShare(true), "share with people") },
            ]),
        ...(session ? [{ label: `Report @${session.host.username}`, icon: <Warning20Icon />, onPress: () => requireAuthThen(openHostReport, undefined, "report") }] : []),
      ]}
    />
    </>
  );

  if (!session) {
    const sessionQuery = live.session;
    return (
      <View style={[styles.root, { paddingTop: insets.top }]}>
        <Header title="Live" onBack={() => navigation.goBack()} />
        {sessionQuery.isError ? (
          <ErrorState error={sessionQuery.error} message="Couldn't load this live." onRetry={() => sessionQuery.refetch()} retrying={sessionQuery.isRefetching} />
        ) : (
          <BrandLoader size="lg" style={styles.loading} accessibilityLabel="Loading live" />
        )}
      </View>
    );
  }

  const accessLock = describeLiveAccessLock(session.access);
  if (!hasJoined || accessLock) {
    return (
      <View style={[styles.root, { paddingTop: insets.top, paddingBottom: insets.bottom + 50 }]}>
        <View style={styles.joinTop}>
          <Pressable accessibilityRole="button" accessibilityLabel="Search" hitSlop={10} onPress={() => navigation.navigate("Search")} style={styles.topButton}>
            <MagnifyingGlass24Icon size={20} color={colors.text} />
          </Pressable>
          <Pressable accessibilityRole="button" accessibilityLabel="Live options" hitSlop={10} onPress={() => setShowViewerLiveOptions(true)} style={styles.topButton}>
            <DotsThreeVertical24Icon size={20} color={colors.text} />
          </Pressable>
        </View>
        <View style={styles.flex} />
        <JoinLiveCard
          session={session}
          showHost={session.isFollowingHost || !!accessLock}
          onWatch={() => setHasJoined(true)}
          onDismiss={() => navigation.goBack()}
          lock={accessLock}
          onLockAction={() => (accessLock?.action === "follow" ? live.followHost() : navigation.navigate("UserProfile", { userId: session.host.id }))}
        />
        <ShareLiveSheet liveId={liveId} visible={showShare} onClose={() => setShowShare(false)} />
        {viewerLiveOptionsSheet}
      </View>
    );
  }

  const showsTitle = isHost || live.isFollowingHost;
  const isHostCameraAllowed = !!cameraPermission?.granted;
  const isShownOverVideo = liveStage.isMultiGuestLayout || doesLiveStageShowVideo(session, isHost, isHostCameraAllowed, media);
  const liveHasProducts = session.products.length > 0;
  const liveStoreId = session.storeId ?? null;
  const hostCanPinProductsToThisLive = isHost && liveStoreId !== null;
  return (
    <View style={[styles.root, { paddingTop: insets.top }]}>
      {liveStage.isMultiGuestLayout ? null : (
        <LiveVideoStage session={session} isHost={isHost} isHostCameraAllowed={isHostCameraAllowed} isPlaybackAllowed={isScreenFocused} media={media} />
      )}
      {isHost || isSponsoredLive ? null : (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Double tap to like this live"
          onPress={likeLiveByDoubleTap}
          style={StyleSheet.absoluteFill}
        />
      )}
      {isHost || isSponsoredLive ? null : <LikeBurst burstKey={likeBurstKey} />}
      {isHost ? null : <LiveViewerMediaControls media={media} topOffset={insets.top + 64} />}
      <LiveStageLayer
        liveId={liveId}
        session={session}
        controller={liveStage}
        isCameraPermissionGranted={isHostCameraAllowed}
        isPlaybackAllowed={isScreenFocused}
        media={media}
      />
      {!isHost && liveSafety.isPaused ? <LiveSafetyOverlay message={liveSafety.safety?.viewerMessage} /> : null}
      <LiveHeader
        onHostLongPress={isHost ? undefined : () => setShowViewerLiveOptions(true)}
        isShownOverVideo={isShownOverVideo}
        session={session}
        showTitle={showsTitle}
        isHost={isHost}
        isFollowingHost={live.isFollowingHost}
        onBack={isHost ? confirmEndLive : () => navigation.goBack()}
        onToggleFollow={() => {
          if (!live.isFollowingHost) livePoints.awardFollowPoints();
          live.followHost();
        }}
        onMore={openLiveOptions}
      />
      {isHost && session.status === "live" ? (
        <LiveCoinSupportControl liveId={liveId} enabled={session.coinDonationsEnabled === true} onUpdated={() => void live.session.refetch()} />
      ) : null}
      {isHost ? (
        <LiveHostStatusBanner notice={hostNotice} topOffset={insets.top + 56} />
      ) : null}
      {isHost && media.mode === "livekit" && !liveStage.isMultiGuestLayout ? (
        <LiveHostControls media={media.host} quality={media.connection.quality} topOffset={insets.top + 110} />
      ) : null}
      {isHost && liveSafety.safety ? (
        <LiveSafetyHostBanner safety={liveSafety.safety} hasAppealed={hasAppealedHold} onAppeal={() => setAppealLiveId(liveId)} />
      ) : null}
      <View style={styles.flex} />
      <View style={styles.bottomRow}>
        <LiveCommentsFeed
          comments={live.comments.data?.data ?? []}
          isShownOverVideo={isShownOverVideo}
          canLoadOlder={live.comments.canLoadOlder}
          isLoadingOlder={live.comments.isFetchingOlder}
          olderError={live.comments.olderError}
          onLoadOlder={live.comments.loadOlder}
          onRetryOlder={live.comments.retryOlder}
        />
        {isSponsoredLive ? null : <LiveReactionRail expanded={reactionsExpanded} onReact={live.sendReaction} isShownOverVideo={isShownOverVideo} />}
      </View>
      <View style={isShownOverVideo ? null : styles.commentBarArea}>
        <LiveCommentBar
          isShownOverVideo={isShownOverVideo}
          isSending={live.sendComment.isPending}
          nextCommentAt={live.nextCommentAt}
          hideComposer={isSponsoredLive}
          onSend={(text, onSuccess) => sendLiveCommentWithAuth(text, live.sendComment.mutateAsync, onSuccess)}
          onToggleReactions={() => setReactionsExpanded((e) => !e)}
          onPressProducts={
            hostCanPinProductsToThisLive ? () => setShowPinProducts(true) : liveHasProducts ? () => setShowProducts(true) : undefined
          }
          onPressTip={viewerCanDonateCoins ? () => setShowTipSheet(true) : undefined}
        />
        <KeyboardSpacer />
      </View>
      {showTipSheet ? (
        <TipSheet target={{ targetType: "live", targetId: liveId, creatorName: session.host.name }} onClose={() => setShowTipSheet(false)} />
      ) : null}
      {hostCanPinProductsToThisLive && liveStoreId ? (
        <LivePinProductsSheet
          visible={showPinProducts}
          liveId={liveId}
          storeId={liveStoreId}
          pinnedProductId={session.pinnedProductId ?? null}
          onClose={() => setShowPinProducts(false)}
        />
      ) : null}
      <ShareLiveSheet liveId={liveId} visible={showShare} onClose={() => setShowShare(false)} onShared={livePoints.awardSharePoints} />
      {isHost ? (
        <>
          <LiveBackgroundSheet visible={showBackgroundSheet} background={cameraBackground} onClose={() => setShowBackgroundSheet(false)} />
          <LiveEndSheet visible={showEndLive} startedAt={session.startedAt} viewers={session.viewers} loading={endingLive} error={endError} onEnd={endLiveAsHost} onClose={() => setShowEndLive(false)} />
          <BottomSheet visible={showHostOptions} onClose={() => setShowHostOptions(false)} title="Live options">
            <View style={styles.hostOptions}>
              <Button title="Change background" variant="neutral" onPress={() => { setShowHostOptions(false); endSheetTimer.current = setTimeout(() => setShowBackgroundSheet(true), 400); }} />
              <Button title="End live" variant="danger" onPress={() => { setShowHostOptions(false); endSheetTimer.current = setTimeout(confirmEndLive, 400); }} />
            </View>
          </BottomSheet>
        </>
      ) : viewerLiveOptionsSheet}
      {isHost ? (
        <LiveSafetyAppealSheet
          liveId={appealLiveId}
          onClose={() => setAppealLiveId(null)}
          onAppealed={() => {
            setHasAppealedHold(true);
            liveSafety.refresh();
          }}
        />
      ) : null}
      {liveHasProducts ? (
      <LiveProductsSheet
        visible={showProducts}
        products={session.products}
        onClose={() => setShowProducts(false)}
        onOpenProduct={(productId) => {
          setShowProducts(false);
          rememberSaleAttribution(productId, { source: "live", id: liveId });
          navigation.navigate("ProductDetail", { productId });
        }}
      />
      ) : null}
    </View>
  );
}

const useStyles = makeThemedStyles((colors, scheme) => StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.background },
  flex: { flex: 1 },
  joinTop: { height: 48, paddingHorizontal: 12, flexDirection: "row", justifyContent: "flex-end", alignItems: "center", gap: 8 },
  topButton: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center", backgroundColor: scheme === "dark" ? "#26282D" : "#F0F2FA" },
  commentBarArea: { backgroundColor: colors.background, borderTopWidth: StyleSheet.hairlineWidth, borderTopColor: colors.divider },
  hostOptions: { gap: 12, paddingBottom: 8 },
  bottomRow: { paddingHorizontal: 12, paddingBottom: 8, flexDirection: "row", alignItems: "flex-end", justifyContent: "space-between", gap: 8 },
  loading: { flex: 1, alignItems: "center", justifyContent: "center" },
}));
