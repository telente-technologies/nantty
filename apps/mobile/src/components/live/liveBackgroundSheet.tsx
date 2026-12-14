import { Pressable, StyleSheet, View } from "react-native";

import { BottomSheet } from "@/components/ui/bottomSheet";
import { Button } from "@/components/ui/button";
import { Text } from "@/components/ui/text";
import type { LiveCameraBackgroundState } from "@/components/live/media/liveCameraBackground.hook";
import { LIVE_CAMERA_BACKGROUNDS } from "@/services/live/liveCameraEffects.service";
import { makeThemedStyles, useTheme } from "@/theme";

interface LiveBackgroundSheetProps {
  readonly visible: boolean;
  readonly background: LiveCameraBackgroundState;
  readonly onClose: () => void;
}

export function LiveBackgroundSheet({ visible, background, onClose }: LiveBackgroundSheetProps) {
  const styles = useStyles();
  const { colors } = useTheme();
  const supported = background.support === "supported";
  const hint = background.supportMessage
    ?? (!background.hasCamera ? "Turn your camera on to preview a background." : background.busy ? "Applying background…" : "Changes apply to your camera before and during your live.");
  return (
    <BottomSheet visible={visible} onClose={onClose} title="Camera background">
      <View style={styles.body}>
        <View style={styles.grid} accessibilityRole="radiogroup">
          {LIVE_CAMERA_BACKGROUNDS.map((option) => {
            const selected = background.choice === option.value;
            const disabled = option.value !== "none" && (!supported || background.busy);
            return (
              <Pressable
                key={option.value}
                accessibilityRole="radio"
                accessibilityLabel={option.label}
                accessibilityState={{ selected, disabled }}
                disabled={disabled}
                onPress={() => background.choose(option.value)}
                style={[styles.option, selected ? styles.optionSelected : null, disabled ? styles.optionDisabled : null]}
              >
                <Text size={14} weight={selected ? 700 : 500} color={selected ? colors.onPrimary : colors.text}>{option.label}</Text>
              </Pressable>
            );
          })}
        </View>
        <Text size={13} color={colors.textMuted} accessibilityLiveRegion="polite">{hint}</Text>
        {background.error ? <Text size={13} color={colors.error} accessibilityLiveRegion="polite">{background.error}</Text> : null}
        {background.error && supported ? <Button title="Retry background" variant="neutral" onPress={background.retry} /> : null}
        <Button title="Done" variant="neutral" onPress={onClose} />
      </View>
    </BottomSheet>
  );
}

const useStyles = makeThemedStyles((colors) => StyleSheet.create({
  body: { paddingHorizontal: 20, paddingBottom: 20, gap: 12 },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  option: { flexGrow: 1, flexBasis: "30%", minHeight: 48, borderRadius: 12, alignItems: "center", justifyContent: "center", backgroundColor: colors.chip, borderWidth: StyleSheet.hairlineWidth, borderColor: colors.divider },
  optionSelected: { backgroundColor: colors.primarySolid, borderColor: colors.primarySolid },
  optionDisabled: { opacity: 0.45 },
}));
