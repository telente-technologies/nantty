import type { ConfirmationRequest } from "@nantty/web-kit";

type Confirm = (request: ConfirmationRequest) => Promise<boolean>;

export async function confirmStageExit(confirm: Confirm, leaveStage: () => void): Promise<void> {
  const confirmed = await confirm({
    title: "Leave the stage?",
    description: "Your camera and microphone will stop. You'll stay in the live as a viewer.",
    confirmLabel: "Leave stage",
    cancelLabel: "Stay on stage",
    intent: "leave",
  });
  if (confirmed) leaveStage();
}

export async function confirmLiveExit(confirm: Confirm, isHost: boolean, mayBeOnStage: boolean, leaveLive: () => void): Promise<void> {
  const description = isHost
    ? "You'll leave this page, but your broadcast will continue. End the broadcast in Studio."
    : mayBeOnStage
      ? "You'll leave the stage and stop watching. Your camera and microphone will stop, but the live will continue."
      : "You'll stop watching. The live will continue.";
  const confirmed = await confirm({ title: "Leave the live?", description, confirmLabel: "Leave live", cancelLabel: "Keep watching", intent: "leave" });
  if (confirmed) leaveLive();
}
