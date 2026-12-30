import { useQuery } from "@tanstack/react-query";
import { Image } from "expo-image";
import { Pressable, ScrollView, Share, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { ArrowLeft24Icon, Share24Icon } from "@/components/icons";
import { Avatar } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { ErrorState } from "@/components/ui/errorState";
import { Skeleton } from "@/components/ui/skeleton";
import { Text } from "@/components/ui/text";
import type { MainScreenProps } from "@/navigation/navigation.types";
import type { LiveTopDonor } from "@/types";
import { liveService } from "@/services/live/live.service";
import { useAuthStore } from "@/store/auth.store";
import { webAppLinks } from "@/config/webAppLinks.config";
import { makeThemedStyles, useTheme } from "@/theme";
import { spacing } from "@/constants/spacing.constant";
import { typeScale } from "@/constants/typography.constant";

export function LiveEndedScreen({ navigation, route }: MainScreenProps<"LiveEnded">) {
  const styles = useStyles();
  const { colors } = useTheme();
  const insets = useSafeAreaInsets();
  const accountId = useAuthStore((state) => state.user?.id ?? null);
  const session = useQuery({ queryKey: ["live", route.params.liveId], queryFn: () => liveService.fetchLiveSessionById(route.params.liveId), refetchOnMount: "always" });
  const confirmedEnded = session.data?.status === "ended" && !session.isFetching && !session.isError;
  const canViewRecap = confirmedEnded && accountId !== null && session.data?.host.id === accountId;
  const analytics = useQuery({ queryKey: ["live-analytics", route.params.liveId, accountId], queryFn: () => liveService.fetchLiveAnalytics(route.params.liveId), enabled: canViewRecap });
  const donations = useQuery({ queryKey: ["live-donations", route.params.liveId, accountId], queryFn: () => liveService.fetchLiveCoinDonations(route.params.liveId), enabled: canViewRecap });
  const hostId = session.data?.host.id;
  const suggested = useQuery({ queryKey: ["suggested-lives"], queryFn: liveService.fetchSuggestedLives });

  return (
    <View style={[styles.root, { paddingTop: insets.top + 12 }]}>
      <View style={styles.header}>
        <Pressable accessibilityRole="button" accessibilityLabel="Go back" style={styles.iconButton} onPress={() => navigation.goBack()}>
          <ArrowLeft24Icon />
        </Pressable>
        <Pressable accessibilityRole="button" accessibilityLabel="Share this live" style={styles.iconButton} onPress={() => Share.share({ message: webAppLinks.live(route.params.liveId) }).catch(() => undefined)}>
          <Share24Icon />
        </Pressable>
      </View>
      <ScrollView contentContainerStyle={{ paddingBottom: insets.bottom + spacing[6] }}>
      {session.isError ? (
        <ErrorState error={session.error} compact message="Couldn't load this live." onRetry={() => session.refetch()} retrying={session.isRefetching} />
      ) : null}
      <View style={styles.host}>
        <Avatar uri={session.data?.host.avatarUrl} size={72} />
        <View style={styles.hostText}>
          {session.data ? (
            <Text size={typeScale.base} weight={600} lineHeight={19.2} align="center">
              {session.data.host.name}
            </Text>
          ) : session.isPending ? (
            <Skeleton width={140} height={18} />
          ) : null}
          <Text size={typeScale.md} lineHeight={16.8} align="center" color={colors.textMuted}>
            {session.isError ? "Live status unavailable" : session.isFetching || !session.data ? "Checking live status…" : session.data.status === "ended" ? "Live ended" : session.data.status === "live" ? "Live is still active" : "Live has not started"}
          </Text>
        </View>
        {hostId ? (
          <Button title="View profile" variant="outline" height={36} style={styles.profileButton} onPress={() => navigation.replace("UserProfile", { userId: hostId })} />
        ) : null}
      </View>
      {canViewRecap ? (
        <View style={styles.analytics}>
          <Text size={typeScale.lg} weight={700} lineHeight={24} accessibilityRole="header">Your live recap</Text>
          {analytics.isPending ? <Skeleton width="100%" height={92} /> : null}
          {analytics.isError ? <ErrorState error={analytics.error} compact message="Couldn't load the live recap." onRetry={() => analytics.refetch()} retrying={analytics.isRefetching} /> : null}
          {analytics.data ? (
            <>
              <View style={styles.hero}>
                <Metric label="Unique viewers" value={analytics.data.uniqueViewers} />
                <Metric label="Duration" value={formatDuration(analytics.data.durationSeconds)} />
                <Metric label="Your coin share" value={donations.data?.creatorCoins ?? (donations.isPending ? "Loading" : "Unavailable")} />
              </View>
              <MetricSection title="Audience">
                <Metric label="Peak viewers" value={analytics.data.peakViewers} />
                <Metric label="Watch time" value={formatDuration(analytics.data.totalWatchSeconds)} />
                <Metric label="Average watch time" value={formatDuration(analytics.data.averageWatchSeconds)} />
                <Metric label="Stage guests" value={analytics.data.stageGuests} />
              </MetricSection>
              <MetricSection title="Engagement">
                <Metric label="Comments" value={analytics.data.comments} />
                <Metric label="People who commented" value={analytics.data.uniqueCommenters} />
                <Metric label="Products added" value={analytics.data.productsAdded} />
              </MetricSection>
              <MetricSection title="Revenue">
                <Metric label="Coins donated" value={donations.data?.coins ?? (donations.isPending ? "Loading" : "Unavailable")} />
                <Metric label="Your coin share" value={donations.data?.creatorCoins ?? (donations.isPending ? "Loading" : "Unavailable")} />
                <Metric label="Donors" value={donations.data?.donorCount ?? (donations.isPending ? "Loading" : "Unavailable")} />
                <Metric label="Donations" value={donations.data?.donationCount ?? (donations.isPending ? "Loading" : "Unavailable")} />
              </MetricSection>
              <MetricSection title="Growth">
                <Metric label="New followers during live" value={analytics.data.newFollowers} />
              </MetricSection>
              {donations.data ? (
                <View style={styles.section}>
                  <Text size={typeScale.base} weight={700} lineHeight={22} accessibilityRole="header">Top donors</Text>
                  {donations.data.topDonors.length === 0 ? (
                    <Text size={typeScale.sm} lineHeight={18} color={colors.textMuted}>No coin donations during this live.</Text>
                  ) : donations.data.topDonors.map((donor, index) => (
                    <View key={donor.userId} style={styles.donorRow} accessible accessibilityLabel={`${index + 1}. ${donorLabel(donor)}: ${donor.coins.toLocaleString()} coins`}>
                      <Text size={typeScale.sm} weight={700} lineHeight={18} color={colors.textMuted}>{index + 1}</Text>
                      <Avatar uri={donor.avatarUrl} size={32} />
                      <Text size={typeScale.sm} weight={600} lineHeight={18} numberOfLines={1} style={styles.donorName}>{donorLabel(donor)}</Text>
                      <Text size={typeScale.sm} lineHeight={18} color={colors.textMuted}>{donor.coins.toLocaleString()} coins</Text>
                    </View>
                  ))}
                </View>
              ) : null}
            </>
          ) : null}
          {donations.isError ? <ErrorState error={donations.error} compact message="Couldn't load donation totals." onRetry={() => donations.refetch()} retrying={donations.isRefetching} /> : null}
          <Text size={typeScale.xs} lineHeight={17} color={colors.textMuted}>Comments exclude removed messages. Products added includes products selected before the live.</Text>
          <Text size={typeScale.xs} lineHeight={17} color={colors.textMuted}>Coin totals are not cash payout amounts. Eligible creator earnings and payout status are shown in your wallet.</Text>
        </View>
      ) : null}
      {suggested.data && suggested.data.length > 0 ? (
        <View style={[styles.sheet, { paddingBottom: insets.bottom }]}>
          <View style={styles.handle} />
          <Text size={typeScale.base} weight={600} lineHeight={19.2} style={styles.sheetTitle} accessibilityRole="header">
            Suggested lives
          </Text>
          <View style={styles.grid}>
            {suggested.data.map((live) => (
              <Pressable
                key={live.id}
                accessibilityRole="button"
                accessibilityLabel={`Watch ${live.host.name}'s live`}
                onPress={() => navigation.replace("Live", { liveId: live.id })}
                style={styles.tile}
              >
                {live.coverUrl ? <Image source={{ uri: live.coverUrl }} style={StyleSheet.absoluteFill} contentFit="cover" /> : null}
              </Pressable>
            ))}
          </View>
        </View>
      ) : null}
      </ScrollView>
    </View>
  );
}

function MetricSection({ title, children }: { readonly title: string; readonly children: React.ReactNode }) {
  const styles = useStyles();
  return <View style={styles.section}><Text size={typeScale.base} weight={700} lineHeight={22} accessibilityRole="header">{title}</Text><View style={styles.metricGrid}>{children}</View></View>;
}

function Metric({ label, value, unavailable = false }: { readonly label: string; readonly value: number | string | null; readonly unavailable?: boolean }) {
  const styles = useStyles();
  const { colors } = useTheme();
  const displayValue = unavailable || value === null ? "Unavailable" : typeof value === "number" ? value.toLocaleString() : value;
  return (
    <View style={styles.metric} accessible accessibilityLabel={`${label}: ${displayValue}`}>
      <Text size={typeScale.xs} lineHeight={16} color={colors.textMuted}>{label}</Text>
      <Text size={typeScale.lg} weight={700} lineHeight={24}>{displayValue}</Text>
    </View>
  );
}

function donorLabel(donor: LiveTopDonor): string {
  if (donor.name) return donor.name;
  return donor.username ? `@${donor.username}` : "Supporter";
}

function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainder = seconds % 60;
  return hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m ${remainder}s`;
}

const useStyles = makeThemedStyles((colors) => StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.background },
  iconButton: { width: 44, height: 44, alignItems: "center", justifyContent: "center" },
  profileButton: { paddingHorizontal: spacing[5] },
  header: { height: 44, paddingHorizontal: 6, flexDirection: "row", justifyContent: "space-between", alignItems: "center" },
  host: { marginTop: spacing[9], alignItems: "center", gap: spacing[3] },
  hostText: { gap: spacing[1], alignItems: "center" },
  analytics: { marginTop: spacing[5], marginHorizontal: spacing[4], padding: spacing[4], gap: spacing[3], borderRadius: 16, borderWidth: StyleSheet.hairlineWidth, borderColor: colors.divider, backgroundColor: colors.surface },
  hero: { flexDirection: "row", flexWrap: "wrap", gap: spacing[2], paddingBottom: spacing[3], borderBottomWidth: StyleSheet.hairlineWidth, borderColor: colors.divider },
  section: { gap: spacing[2], paddingTop: spacing[2] },
  metricGrid: { flexDirection: "row", flexWrap: "wrap", gap: spacing[2] },
  donorRow: { flexDirection: "row", alignItems: "center", gap: spacing[2], minHeight: 44 },
  donorName: { flex: 1 },
  metric: { flexGrow: 1, flexBasis: "42%", minHeight: 64, padding: spacing[2], gap: spacing[1], borderRadius: 10, backgroundColor: colors.background },
  sheet: {
    marginTop: spacing[6],
    borderTopLeftRadius: 24,
    borderTopRightRadius: 24,
    borderWidth: StyleSheet.hairlineWidth,
    borderBottomWidth: 0,
    borderColor: colors.divider,
    backgroundColor: colors.surface,
    overflow: "hidden",
  },
  handle: { alignSelf: "center", marginTop: spacing[3], width: 46, height: 4, borderRadius: 99, backgroundColor: colors.divider },
  sheetTitle: { marginTop: spacing[6], marginHorizontal: spacing[4] },
  grid: { paddingHorizontal: spacing[4], paddingTop: spacing[4], paddingBottom: spacing[6], flexDirection: "row", flexWrap: "wrap", gap: spacing[2] },
  tile: { width: 177, height: 254, borderRadius: 12, backgroundColor: colors.placeholder, overflow: "hidden", flexGrow: 1, flexBasis: "45%" },
}));
