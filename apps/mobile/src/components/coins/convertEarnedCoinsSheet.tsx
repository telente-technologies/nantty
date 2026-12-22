import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";

import { CountryRequiredPicker, isCountryRequiredError } from "@/components/checkout/countryRequiredPicker";
import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/input";
import { Text } from "@/components/ui/text";
import { ApiError } from "@/errors/api.error";
import { coinsService } from "@/services/money/coins.service";
import { useAuthStore } from "@/store/auth.store";
import { formatMoneyForDisplay } from "@/utils/formatMoney.util";

import { COIN_BALANCE_QUERY_KEY, describeCoinError, formatCoinAmount, useCoinBalance } from "./coinWallet.hook";
import { beginCoinConversion, clearSettledCoinConversion, matchesConversionReceipt, readPendingCoinConversion, type PendingCoinConversion } from "./pendingCoinConversion.service";

export interface ConvertEarnedCoinsSheetProps {
  readonly visible: boolean;
  readonly onClose: () => void;
}

export function ConvertEarnedCoinsSheet({ visible, onClose }: ConvertEarnedCoinsSheetProps) {
  const accountId = useAuthStore((state) => state.user?.id ?? null);
  const queryClient = useQueryClient();
  const [typedCoins, setTypedCoins] = useState("");
  const [countryNeeded, setCountryNeeded] = useState(false);
  const [restoredAccount, setRestoredAccount] = useState<string | null>(null);
  const [pending, setPending] = useState<PendingCoinConversion | null>(null);
  const [readFailed, setReadFailed] = useState(false);
  const [readAttempt, setReadAttempt] = useState(0);
  const balance = useCoinBalance(visible);
  const coins = Number.parseInt(typedCoins, 10);
  const hasValidAmount = Number.isSafeInteger(coins) && coins > 0 && coins <= 100_000_000 && coins <= (balance.data?.earnedCoins ?? 0);
  const ready = accountId !== null && restoredAccount === accountId && !readFailed;
  const active = pending?.accountId === accountId ? pending : null;
  const quote = useQuery({
    queryKey: ["earned-coin-conversion-quote", accountId, coins],
    queryFn: () => coinsService.quoteEarnedConversion(coins),
    enabled: visible && ready && !active && hasValidAmount && !countryNeeded,
    staleTime: 0,
    retry: false,
  });
  const canConfirm = ready && !active && hasValidAmount && quote.isSuccess && !quote.isFetching &&
    quote.data.coins === coins && Number.isSafeInteger(quote.data.cash.amountMinor) &&
    quote.data.cash.amountMinor > 0 && quote.data.cash.amountMinor >= quote.data.minimumPayout.amountMinor;

  useEffect(() => {
    let cancelled = false;
    setRestoredAccount(null);
    setPending(null);
    setReadFailed(false);
    setTypedCoins("");
    if (accountId && visible) {
      readPendingCoinConversion(accountId).then((attempt) => {
        if (cancelled) return;
        setPending(attempt);
        setRestoredAccount(accountId);
      }).catch(() => {
        if (!cancelled) setReadFailed(true);
      });
    }
    return () => { cancelled = true; };
  }, [accountId, visible, readAttempt]);

  const convert = useMutation({
    mutationFn: async () => {
      if (!accountId || !ready || useAuthStore.getState().user?.id !== accountId) throw new Error("Sign in to recover your conversion.");
      const attempt = active ?? (canConfirm && quote.data
        ? await beginCoinConversion(accountId, coins, quote.data.cash.amountMinor, quote.data.cash.currency)
        : null);
      if (!attempt) throw new Error("Refresh the conversion quote before confirming.");
      setPending(attempt);
      if (useAuthStore.getState().user?.id !== attempt.accountId) throw new Error("Account changed. Return to the original account.");
      try {
        const receipt = await coinsService.convertEarnedCoins(attempt.coins, attempt.cashMinor, attempt.currency, attempt.idempotencyKey);
        if (!matchesConversionReceipt(attempt, receipt)) throw new Error("Conversion receipt could not be verified. Retry recovery.");
        await clearSettledCoinConversion(attempt);
        return receipt;
      } catch (error) {
        if (error instanceof ApiError && error.code === "CONVERSION_RATE_CHANGED") {
          await clearSettledCoinConversion(attempt);
          setPending(null);
          void queryClient.invalidateQueries({ queryKey: ["earned-coin-conversion-quote"] });
        }
        throw error;
      }
    },
    onSuccess: () => {
      setPending(null);
      void queryClient.invalidateQueries({ queryKey: COIN_BALANCE_QUERY_KEY });
      void queryClient.invalidateQueries({ queryKey: ["coin-activity"] });
    },
    onError: (error) => {
      if (isCountryRequiredError(error)) setCountryNeeded(true);
    },
  });

  const closeAndReset = () => {
    if (convert.isPending) return;
    setCountryNeeded(false);
    convert.reset();
    onClose();
  };

  return (
    <BottomSheet visible={visible} onClose={closeAndReset} title="Convert earned coins" floating scrollable>
      <View style={styles.body}>
        {countryNeeded || (!active && isCountryRequiredError(quote.error)) ? (
          <CountryRequiredPicker onSaved={() => { setCountryNeeded(false); void quote.refetch(); }} />
        ) : convert.isSuccess ? (
          <View style={styles.receipt} accessibilityLiveRegion="polite">
            <Text size={16} weight={600}>Converted</Text>
            <Text size={14}>You received {formatMoneyForDisplay(convert.data.cash)} for {formatCoinAmount(convert.data.coins)}.</Text>
            <Text size={13}>{formatCoinAmount(convert.data.earnedCoinsRemaining)} earned coins remaining.</Text>
            <Button title="Done" onPress={closeAndReset} />
          </View>
        ) : readFailed ? (
          <View style={styles.receipt}>
            <Text size={13}>Secure conversion recovery is unavailable.</Text>
            <Button title="Retry recovery" onPress={() => setReadAttempt((n) => n + 1)} />
          </View>
        ) : !ready ? <Text size={13}>Checking secure conversion recovery…</Text> : active ? (
          <View style={styles.receipt}>
            <Text size={14}>A conversion for {formatCoinAmount(active.coins)} is awaiting confirmation.</Text>
            <Text size={13}>{formatMoneyForDisplay({ amountMinor: active.cashMinor, currency: active.currency })}</Text>
            <Button title="Resolve conversion" loading={convert.isPending} onPress={() => convert.mutate()} />
          </View>
        ) : (
          <>
            <Text size={13}>{formatCoinAmount(balance.data?.earnedCoins ?? 0)} earned coins available.</Text>
            <TextField label="Earned coins to convert" value={typedCoins}
              onChangeText={(text) => setTypedCoins(text.replace(/[^0-9]/g, "").slice(0, 8))} keyboardType="number-pad" />
            {hasValidAmount && quote.isFetching ? <Text size={13}>Loading conversion quote…</Text> : null}
            {hasValidAmount && quote.isError ? (
              <View style={styles.receipt}>
                <Text size={12}>{describeCoinError(quote.error)}</Text>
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
            <Button title="Convert" disabled={!canConfirm} loading={convert.isPending} onPress={() => convert.mutate()} />
          </>
        )}
        {convert.isError && !isCountryRequiredError(convert.error) ? <Text size={12}>{describeCoinError(convert.error)}</Text> : null}
      </View>
    </BottomSheet>
  );
}

const styles = StyleSheet.create({
  body: { paddingBottom: 4, gap: 12 },
  receipt: { gap: 8 },
});
