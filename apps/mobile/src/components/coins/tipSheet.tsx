import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";

import { Coin24Icon, Gift24Icon, SealCheck20Icon } from "@/components/icons";
import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { TextField } from "@/components/ui/input";
import { Text } from "@/components/ui/text";
import { makeThemedStyles, useTheme } from "@/theme";
import { generateIdempotencyKey } from "@/services/core/apiClient.service";
import { coinsService } from "@/services/money/coins.service";
import { useAuthStore } from "@/store/auth.store";
import { clearPendingLiveDonation, readPendingLiveDonation, savePendingLiveDonation, type PendingLiveDonation } from "./pendingLiveDonation.service";
import type { ID, TipTargetType } from "@/types";

import { BuyCoinsSheet } from "./buyCoinsSheet";
import { CoinBalanceChip } from "./coinBalanceChip";
import { COIN_BALANCE_QUERY_KEY, describeCoinError, formatCoinAmount, isNotEnoughCoinsError } from "./coinWallet.hook";
import { CoinAmountWithIcon } from "./coinAmount";

const PRESET_TIP_AMOUNTS = [10, 50, 100, 500] as const;

export interface TipTarget {
  readonly targetType: TipTargetType;
  readonly targetId: ID;
  readonly creatorName: string;
}

export function TipSheet({ target, onClose }: { target: TipTarget | null; onClose: () => void }) {
  const { colors } = useTheme();
  const styles = useStyles();
  const queryClient = useQueryClient();
  const [selectedPresetCoins, setSelectedPresetCoins] = useState<number | null>(PRESET_TIP_AMOUNTS[1]);
  const [customCoins, setCustomCoins] = useState("");
  const [donationNote, setDonationNote] = useState("");
  const [isBuyCoinsOpen, setIsBuyCoinsOpen] = useState(false);
  const pendingTipIdempotencyKey = useRef<string | null>(null);
  const accountId = useAuthStore((state) => state.user?.id ?? null);
  const [pendingDonation, setPendingDonation] = useState<PendingLiveDonation | null>(null);
  const [loadedAccount, setLoadedAccount] = useState<string | null>(null);
  const [recoveryError, setRecoveryError] = useState(false);
  const sentDonation = useRef<PendingLiveDonation | null>(null);
  const coins = customCoins ? Number.parseInt(customCoins, 10) : (selectedPresetCoins ?? 0);
  const isProfileGift = target?.targetType === "profile";
  const isLiveDonation = target?.targetType === "live";
  const actionLabel = isLiveDonation ? "Donate" : isProfileGift ? "Gift" : "Tip";

  useEffect(() => {
    let active = true;
    setLoadedAccount(null);
    setPendingDonation(null);
    setRecoveryError(false);
    if (!isLiveDonation || !accountId) return () => { active = false; };
    void readPendingLiveDonation(accountId).then((saved) => {
      if (!active) return;
      setPendingDonation(saved);
      if (saved?.liveId === target?.targetId) {
        setCustomCoins(String(saved.coins));
        setDonationNote(saved.note);
      }
      setLoadedAccount(accountId);
    }).catch(() => { if (active) setRecoveryError(true); });
    return () => { active = false; };
  }, [accountId, isLiveDonation, target?.targetId]);

  const sendTip = useMutation({
    mutationFn: async () => {
      if (!target) throw new Error("Choose a recipient.");
      if (isLiveDonation) {
        if (!accountId || loadedAccount !== accountId || recoveryError) throw new Error("Donation recovery is unavailable.");
        const saved = await readPendingLiveDonation(accountId);
        if (saved && saved.liveId !== target.targetId) throw new Error("Resolve your earlier live donation first.");
        const attempt = saved ?? { accountId, liveId: target.targetId, coins, note: donationNote.trim(), idempotencyKey: generateIdempotencyKey() };
        await savePendingLiveDonation(attempt);
        sentDonation.current = attempt;
        setPendingDonation(attempt);
        return coinsService.sendTip({ targetType: "live", targetId: attempt.liveId, coins: attempt.coins, ...(attempt.note ? { note: attempt.note } : {}) }, attempt.idempotencyKey);
      }
      sentDonation.current = null;
      pendingTipIdempotencyKey.current ??= generateIdempotencyKey();
      const note = donationNote.trim();
      return coinsService.sendTip({
        targetType: target!.targetType,
        targetId: target!.targetId,
        coins,
        ...(isLiveDonation && note ? { note } : {}),
      }, pendingTipIdempotencyKey.current);
    },
    onSuccess: async () => {
      pendingTipIdempotencyKey.current = null;
      const attempt = sentDonation.current;
      if (attempt) {
        try {
          await clearPendingLiveDonation(attempt.accountId, attempt.idempotencyKey);
          sentDonation.current = null;
          if (accountId === attempt.accountId) setPendingDonation(null);
        } catch {
          if (accountId === attempt.accountId) setRecoveryError(true);
        }
      }
      queryClient.invalidateQueries({ queryKey: COIN_BALANCE_QUERY_KEY });
    },
    onError: (error) => {
      if (isNotEnoughCoinsError(error)) setIsBuyCoinsOpen(true);
    },
  });

  const changeAmount = (change: () => void) => {
    if (isLiveDonation && pendingDonation) return;
    change();
    pendingTipIdempotencyKey.current = null;
    sendTip.reset();
  };

  const closeAndReset = () => {
    if (isLiveDonation && pendingDonation) { onClose(); return; }
    changeAmount(() => setCustomCoins(""));
    setDonationNote("");
    onClose();
  };

  return (
    <>
      <BottomSheet visible={!!target && !isBuyCoinsOpen} onClose={closeAndReset} title={`${actionLabel} ${target?.creatorName ?? ""}`} subtitle={isLiveDonation ? "Send coins directly to the live host." : undefined} floating scrollable>
        <View style={styles.body}>
          <View style={{ width: 40, height: 40, borderRadius: 20, alignItems: "center", justifyContent: "center", backgroundColor: colors.chip }}>
            {sendTip.isSuccess ? <SealCheck20Icon size={22} color={colors.textMuted} /> : isLiveDonation ? <Coin24Icon size={22} /> : <Gift24Icon size={22} color={colors.textMuted} />}
          </View>
          <CoinBalanceChip onPress={() => setIsBuyCoinsOpen(true)} />
          {sendTip.isSuccess ? (
            <Text size={14} lineHeight={16.8} color={colors.success} accessibilityLiveRegion="polite">
              {isLiveDonation ? `You donated ${formatCoinAmount(sendTip.data.coins)} to ${target?.creatorName}. Thank you for supporting this live.` : isProfileGift ? `Gift credited to ${target?.creatorName}.` : `You tipped ${formatCoinAmount(sendTip.data.coins)}. Thank you for supporting ${target?.creatorName}!`}
            </Text>
          ) : (
            <>
              <View style={styles.presets}>
                {PRESET_TIP_AMOUNTS.map((amount) => {
                  const isSelected = !customCoins && selectedPresetCoins === amount;
                  return (
                    <Pressable
                      key={amount}
                      accessibilityRole="button"
                      accessibilityState={{ selected: isSelected }}
                      accessibilityLabel={formatCoinAmount(amount)}
                      onPress={() => changeAmount(() => {
                        setCustomCoins("");
                        setSelectedPresetCoins(amount);
                      })}
                      style={[styles.preset, isSelected ? styles.presetSelected : null]}
                    >
                      <CoinAmountWithIcon label={String(amount)} />
                    </Pressable>
                  );
                })}
              </View>
              <TextField
                label="Or enter an amount"
                value={customCoins}
                onChangeText={(text) => changeAmount(() => setCustomCoins(text.replace(/[^0-9]/g, "").slice(0, 6)))}
                keyboardType="number-pad"
              />
              {isLiveDonation ? (
                <TextField
                  label="Add a note (optional)"
                  testID="live-tip-note-field"
                  value={donationNote}
                  editable={!pendingDonation}
                  onChangeText={(value) => setDonationNote(Array.from(value).slice(0, 280).join(""))}
                  multiline
                  maxLength={280}
                  textAlignVertical="top"
                  boxStyle={{ height: 88, alignItems: "flex-start", paddingVertical: 8 }}
                  accessibilityHint="Add a message for the live host, up to 280 characters."
                />
              ) : null}
              {isLiveDonation && (recoveryError || (pendingDonation && pendingDonation.liveId !== target?.targetId)) ? (
                <Text size={12} color={colors.error}>Resolve your earlier donation before sending another.</Text>
              ) : null}
              {isLiveDonation && pendingDonation?.liveId === target?.targetId ? (
                <Text size={12} color={colors.textMuted}>A donation is awaiting confirmation. Retry to check the same request.</Text>
              ) : null}
              {sendTip.isError ? (
                <Text size={12} lineHeight={16.8} color={colors.error}>
                  {describeCoinError(sendTip.error)}
                </Text>
              ) : null}
              <Button
                title={isLiveDonation && pendingDonation ? "Retry donation" : coins > 0 ? `${actionLabel} ${formatCoinAmount(coins)}` : "Choose an amount"}
                disabled={!(coins > 0) || !target || (isLiveDonation && (loadedAccount !== accountId || !accountId || recoveryError || (pendingDonation !== null && pendingDonation.liveId !== target?.targetId)))}
                loading={sendTip.isPending}
                onPress={() => sendTip.mutate()}
              />
            </>
          )}
        </View>
      </BottomSheet>
      <BuyCoinsSheet visible={isBuyCoinsOpen} onClose={() => setIsBuyCoinsOpen(false)} />
    </>
  );
}

const useStyles = makeThemedStyles((colors) => StyleSheet.create({
  body: { paddingBottom: 4, gap: 12 },
  presets: { flexDirection: "row", gap: 8 },
  preset: {
    flex: 1,
    height: 44,
    borderRadius: 8,
    borderWidth: 1,
    borderColor: colors.divider,
    alignItems: "center",
    justifyContent: "center",
  },
  presetSelected: { borderColor: colors.primary, backgroundColor: colors.primaryTint },
}));
