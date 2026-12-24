"use client";

import { useCallback, useEffect, useState } from "react";

import { StepUpCancelledError, useStepUpPrompt } from "@/components/wallet/stepUpDialog";
import { Button } from "@/components/ui/button";
import { Callout } from "@/components/ui/feedback";
import { Panel } from "@/components/ui/panel";
import { readErrorMessageForDisplay, sendSellerApiRequest } from "@/services/clientApi.service";
import { createUsdPayoutDestinationLink, refreshUsdPayoutDestination, type UsdPayoutDestinationStatus } from "@/services/usdPayoutDestination.service";

export function UsdPayoutDestination() {
  const [destination, setDestination] = useState<UsdPayoutDestinationStatus | null>(null);
  const [url, setUrl] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { withStepUp, stepUpDialog } = useStepUpPrompt();

  const refresh = useCallback(async () => {
    try {
      const result = await refreshUsdPayoutDestination(sendSellerApiRequest);
      setDestination(result);
      setError(null);
    } catch (failure) {
      setError(readErrorMessageForDisplay(failure));
    }
  }, []);

  useEffect(() => {
    void refresh();
    const onFocus = () => void refresh();
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, [refresh]);

  async function enroll() {
    setBusy(true);
    setError(null);
    setUrl(null);
    try {
      setUrl(await createUsdPayoutDestinationLink(sendSellerApiRequest, withStepUp));
    } catch (failure) {
      if (!(failure instanceof StepUpCancelledError)) setError(readErrorMessageForDisplay(failure));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel title="USD payout destination" description="Add a USD bank account in your own name for direct sales. Approval is required before accepting USD orders.">
      {stepUpDialog}
      <p role="status">{destination ? `Status: ${destination.status.replaceAll("_", " ")}${destination.accountLast4 ? ` •••• ${destination.accountLast4}` : ""}` : "Checking destination…"}</p>
      {error ? <Callout tone="error">{error}</Callout> : null}
      <Button isBusy={busy} onClick={() => void enroll()}>Add or change USD bank account</Button>{" "}
      <Button onClick={() => void refresh()}>Refresh status</Button>
      {url ? <p><a href={url} target="_blank" rel="noopener noreferrer">Open secure bank setup</a></p> : null}
    </Panel>
  );
}
