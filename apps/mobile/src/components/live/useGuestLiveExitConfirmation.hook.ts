import { usePreventRemove, type NavigationAction } from "@react-navigation/native";
import { useRef } from "react";
import { Alert } from "react-native";

export function showGuestLiveExitConfirmation(
  confirming: { current: boolean },
  dispatch: (action: NavigationAction) => void,
  action: NavigationAction,
) {
  if (confirming.current) return;
  confirming.current = true;
  Alert.alert("Leave this live?", "You are on stage. Leaving will remove your stage seat and disconnect your microphone and camera.", [
    { text: "Stay on stage", style: "cancel", onPress: () => { confirming.current = false; } },
    { text: "Leave live", style: "destructive", onPress: () => { confirming.current = false; dispatch(action); } },
  ], { cancelable: true, onDismiss: () => { confirming.current = false; } });
}

export function useGuestLiveExitConfirmation(
  enabled: boolean,
  dispatch: (action: NavigationAction) => void,
  usePreventRemoveHook: typeof usePreventRemove = usePreventRemove,
) {
  const confirming = useRef(false);
  usePreventRemoveHook(enabled, ({ data }) => showGuestLiveExitConfirmation(confirming, dispatch, data.action));
}
