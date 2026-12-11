import { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";

import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { Text } from "@/components/ui/text";
import { makeThemedStyles, useTheme } from "@/theme";

interface LiveEndSheetProps {
  readonly visible: boolean;
  readonly startedAt: string | null | undefined;
  readonly viewers: number;
  readonly loading: boolean;
  readonly error: boolean;
  readonly onEnd: () => void;
  readonly onClose: () => void;
}

export function LiveEndSheet({ visible, startedAt, viewers, loading, error, onEnd, onClose }: LiveEndSheetProps) {
  const styles = useStyles();
  const { colors } = useTheme();
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!visible) return;
    setNow(Date.now());
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, [visible]);
  const start = startedAt ? Date.parse(startedAt) : NaN;
  const seconds = Number.isFinite(start) ? Math.max(0, Math.floor((now - start) / 1000)) : null;
  const duration = seconds === null ? "Unavailable" : `${Math.floor(seconds / 3600)}:${String(Math.floor(seconds / 60) % 60).padStart(2, "0")}:${String(seconds % 60).padStart(2, "0")}`;
  return (
    <BottomSheet visible={visible} onClose={onClose} dismissible={!loading} title="End your live?">
      <View style={styles.body}>
        <Text size={14} color={colors.textMuted}>Viewers will be disconnected. Your recap will be available after the live ends.</Text>
        <Text size={14}>Duration: {duration} · {viewers} watching</Text>
        {error ? <Text size={13} color={colors.error} accessibilityLiveRegion="polite">Couldn't end your live. Check your connection and try again.</Text> : null}
        <Button title="End live" variant="danger" loading={loading} onPress={onEnd} />
        <Button title="Keep streaming" variant="neutral" disabled={loading} onPress={onClose} />
      </View>
    </BottomSheet>
  );
}

const useStyles = makeThemedStyles(() => StyleSheet.create({ body: { gap: 12, paddingBottom: 8 } }));
