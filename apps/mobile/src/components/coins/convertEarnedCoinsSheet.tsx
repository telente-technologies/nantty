import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { StyleSheet, View } from "react-native";

import { CountryRequiredPicker, isCountryRequiredError } from "@/components/checkout/countryRequiredPicker";
import { Repeat24Icon, SealCheck20Icon } from "@/components/icons";
import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/input";
import { Text } from "@/components/ui/text";
import { useTheme } from "@/theme";
import { generateIdempotencyKey } from "@/services/core/apiClient.service";
import { coinsService } from "@/services/money/coins.service";
import { formatMoneyForDisplay } from "@/utils/formatMoney.util";

import { COIN_BALANCE_QUERY_KEY, describeCoinError, formatCoinAmount, useCoinBalance } from "./coinWallet.hook";

export interface ConvertEarnedCoinsSheetProps {
  readonly visible: boolean;
  readonly onClose: () => void;
}

export function ConvertEarnedCoinsSheet({ visible, onClose }: ConvertEarnedCoinsSheetProps) {
  const { colors } = useTheme();
  const queryClient = useQueryClient();
  const [typedCoins, setTypedCoins] = useState("");
  const pendingKeys = useRef(new Map<string, string>());
  const [countryNeeded, setCountryNeeded] = useState(false);
  const balance = useCoinBalance(visible);
  const earned = balance.data?.earnedCoins ?? 0;
  const coins = Number.parseInt(typedCoins, 10);
  const hasValidAmount = Number.isInteger(coins) && coins > 0 && coins <= earned;
  const quote = useQuery({
    queryKey: ["earned-coin-conversion-quote", coins],
    queryFn: () => coinsService.quoteEarnedConversion(coins),
    enabled: visible && hasValidAmount && !countryNeeded,
    staleTime: 0,
    retry: false,
  });
  const canConfirm = hasValidAmount && quote.isSuccess && !quote.isFetching &&
    quote.data.coins === coins && Number.isSafeInteger(quote.data.cash.amountMinor) &&
    quote.data.cash.amountMinor > 0 && quote.data.cash.amountMinor >= quote.data.minimumPayout.amountMinor;

  const convert = useMutation({
    mutationFn: () => {
      if (!canConfirm || !quote.data) throw new Error("Refresh the conversion quote before confirming.");
      const fingerprint = JSON.stringify([coins, quote.data.cash.amountMinor, quote.data.cash.currency]);
      let key = pendingKeys.current.get(fingerprint);
      if (!key) {
        key = generateIdempotencyKey();
        pendingKeys.current.set(fingerprint, key);
      }
      return coinsService.convertEarnedCoins(coins, quote.data.cash.amountMinor, quote.data.cash.currency, key);
    },
    onError: (error) => {
      if (!isCountryRequiredError(error)) {
        void quote.refetch();
        return;
      }
      setCountryNeeded(true);
    },
    onSuccess: () => {
      pendingKeys.current.clear();
      queryClient.invalidateQueries({ queryKey: COIN_BALANCE_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: ["coin-activity"] });
    },
  });

  const closeAndReset = () => {
    setTypedCoins("");
    setCountryNeeded(false);
    convert.reset();
    onClose();
  };

  return (
    <BottomSheet visible={visible} onClose={closeAndReset} title="Convert earned coins" floating scrollable>
      <View style={styles.body}>
        <View style={{ width: 40, height: 40, borderRadius: 20, alignItems: "center", justifyContent: "center", backgroundColor: colors.chip }}>
          {convert.isSuccess ? <SealCheck20Icon size={22} color={colors.textMuted} /> : <Repeat24Icon size={22} color={colors.textMuted} />}
        </View>
        {countryNeeded || isCountryRequiredError(quote.error) ? (
          <CountryRequiredPicker
            onSaved={() => {
              setCountryNeeded(false);
              void quote.refetch();
            }}
          />
        ) : convert.isSuccess ? (
          <View style={styles.receipt} accessibilityLiveRegion="polite">
            <Text size={16} weight={600} lineHeight={19.2} color={colors.success}>Converted</Text>
            <Text size={14} lineHeight={16.8}>
              You received {formatMoneyForDisplay(convert.data.cash)} for {formatCoinAmount(convert.data.coins)}.
            </Text>
            <Text size={13} lineHeight={16.9} color={colors.textMuted}>
              {formatCoinAmount(convert.data.earnedCoinsRemaining)} earned coins remaining.
            </Text>
            <Button title="Done" onPress={closeAndReset} />
          </View>
        ) : (
          <>
            <Text size={13} lineHeight={16.9} color={colors.textMuted}>{formatCoinAmount(earned)} earned coins available.</Text>
            <TextField
              label="Earned coins to convert"
              value={typedCoins}
              onChangeText={(text) => {
                            setTypedCoins(text.replace(/[^0-9]/g, "").slice(0, 7));
              }}
              keyboardType="number-pad"
            />
            {typedCoins && !hasValidAmount ? (
              <Text size={12} lineHeight={16.8} color={colors.error}>Enter an amount up to your earned coins.</Text>
            ) : null}
            {hasValidAmount && quote.isFetching ? <Text size={13}>Loading conversion quote…</Text> : null}
            {hasValidAmount && quote.isError ? (
              <View style={styles.receipt}>
                <Text size={12} color={colors.error}>{describeCoinError(quote.error)}</Text>
                <Button title="Retry quote" onPress={() => void quote.refetch()} />
              </View>
            ) : null}
            {hasValidAmount && quote.isSuccess && !quote.isFetching ? (
              <View style={styles.receipt}>
                <Text size={13}>Rate: {formatMoneyForDisplay(quote.data.valuePerCoin)} per coin</Text>
                <Text size={14}>Gross: {formatMoneyForDisplay(quote.data.cash)}</Text>
                <Text size={13}>Conversion fee: {formatMoneyForDisplay(quote.data.conversionFee)}</Text>
                <Text size={13}>Held at conversion: {formatMoneyForDisplay(quote.data.held)}</Text>
                <Text size={14} weight={600}>Net payable: {formatMoneyForDisplay(quote.data.netPayable)}</Text>
                <Text size={12} color={colors.textMuted}>Minimum: {formatMoneyForDisplay(quote.data.minimumPayout)}. Withdrawal fees and holds are assessed separately.</Text>
              </View>
            ) : null}
            {convert.isError && !isCountryRequiredError(convert.error) ? (
              <Text size={12} lineHeight={16.8} color={colors.error}>{describeCoinError(convert.error)}</Text>
            ) : null}
            <Button
              title={hasValidAmount ? `Convert ${formatCoinAmount(coins)}` : "Convert"}
              disabled={!canConfirm}
              loading={convert.isPending}
              onPress={() => convert.mutate()}
            />
          </>
        )}
      </View>
    </BottomSheet>
  );
}

const styles = StyleSheet.create({
  body: { paddingBottom: 4, gap: 12 },
  receipt: { gap: 8 },
});
