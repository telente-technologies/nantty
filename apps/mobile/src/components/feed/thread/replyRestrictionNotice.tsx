import { Pressable, StyleSheet, View } from "react-native";

import { LockSimple24Icon } from "@/components/icons";
import { Text } from "@/components/ui/text";
import { makeThemedStyles, useTheme } from "@/theme";

export function ReplyRestrictionNotice({ message, actionLabel, onAction }: { readonly message: string; readonly actionLabel?: string; readonly onAction?: () => void }) {
  const { colors } = useTheme();
  const styles = useStyles();

  return (
    <View style={styles.root}>
      <LockSimple24Icon size={18} color={colors.textMuted} />
      <View style={styles.content}>
        <Text size={14} weight={600} lineHeight={18}>Who can reply?</Text>
        <Text size={13} lineHeight={18} color={colors.textMuted}>{message}</Text>
        {actionLabel && onAction ? <Pressable accessibilityRole="button" onPress={onAction}><Text size={13} weight={600} lineHeight={18} color={colors.primary}>{actionLabel}</Text></Pressable> : null}
      </View>
    </View>
  );
}

const useStyles = makeThemedStyles((colors) => StyleSheet.create({
  root: { flexDirection: "row", alignItems: "center", gap: 12, minHeight: 44 },
  content: { flex: 1 },
}));
