import { usePreventRemove, type NavigationAction } from "@react-navigation/native";
import { useRef } from "react";
import { Alert } from "react-native";

export function useGuestLiveExitConfirmation(enabled: boolean, dispatch: (action: NavigationAction) => void) {
  const confirming = useRef(false);
  usePreventRemove(enabled, ({ data }) => {
    if (confirming.current) return;
    confirming.current = true;
    Alert.alert("Leave this live?", "You are on stage. Leaving will remove your stage seat and disconnect your microphone and camera.", [
      { text: "Stay on stage", style: "cancel", onPress: () => { confirming.current = false; } },
      { text: "Leave live", style: "destructive", onPress: () => { confirming.current = false; dispatch(data.action); } },
    ], { cancelable: true, onDismiss: () => { confirming.current = false; } });
  });
}
