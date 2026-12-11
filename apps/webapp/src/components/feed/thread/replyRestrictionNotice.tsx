import { LockIcon } from "@/components/ui/icons";
import type { ReplyRestriction } from "@/types/postAudience.type";

import composerStyles from "./threadComposer.module.css";

export function ReplyRestrictionNotice({ restriction, actionLabel, onAction }: { readonly restriction: Pick<ReplyRestriction, "message">; readonly actionLabel?: string; readonly onAction?: () => void }) {
  return (
    <div className={[composerStyles.composer, composerStyles.restricted].join(" ")} role="note" aria-label="Who can reply?">
      <LockIcon size={18} />
      <p className={composerStyles.restrictedText}>
        <strong>Who can reply?</strong>
        <span>{restriction.message}</span>
        {actionLabel && onAction ? <button type="button" onClick={onAction}>{actionLabel}</button> : null}
      </p>
    </div>
  );
}
