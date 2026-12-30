import { useMutation, useQuery } from "@tanstack/react-query";
import { View } from "react-native";

import { Button } from "@/components/ui/button";
import { Text } from "@/components/ui/text";
import { StepUpCancelledError, useStepUpPrompt } from "@/components/wallet/stepUpSheet";
import { payoutOnboardingService } from "@/services/commerce/payoutOnboarding.service";
import { useTheme } from "@/theme";

export function UsdPayoutDestination() {
  const { colors } = useTheme();
  const { withStepUp, stepUpSheet } = useStepUpPrompt();
  const destination = useQuery({ queryKey: ["payoutOnboarding", "usdDestination"], queryFn: payoutOnboardingService.refreshPayoutDestinations, retry: false });
  const enroll = useMutation({
    mutationFn: () => withStepUp(async (token) => {
      const link = await payoutOnboardingService.createPayoutDestinationLink(token);
      const parsed = new URL(link.url);
      if (parsed.protocol !== "https:" || parsed.username || parsed.password || !(parsed.hostname === "bachs.io" || parsed.hostname.endsWith(".bachs.io"))) throw new Error("The secure bank setup link is invalid.");
      return payoutOnboardingService.openPayoutDestinationPage(link);
    }),
    onSettled: () => void destination.refetch(),
  });

  return (
    <View style={{ gap: 8 }}>
      <Text size={16} weight={600}>USD payout destination</Text>
      <Text size={13} color={colors.textMuted}>Add a USD bank account in your own name for direct sales. Approval is required before accepting USD orders.</Text>
      <Text size={13}>Status: {destination.data ? destination.data.status.replaceAll("_", " ") : "checking"}{destination.data?.accountLast4 ? ` •••• ${destination.data.accountLast4}` : ""}</Text>
      {destination.isError ? <Text size={12} color={colors.error}>{destination.error.message}</Text> : null}
      {enroll.isError && !(enroll.error instanceof StepUpCancelledError) ? <Text size={12} color={colors.error}>{enroll.error.message}</Text> : null}
      {stepUpSheet}
      <Button title="Add or change USD bank account" loading={enroll.isPending} onPress={() => enroll.mutate()} />
      <Button title="Refresh status" loading={destination.isFetching} onPress={() => void destination.refetch()} />
    </View>
  );
}
