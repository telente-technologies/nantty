export function LiveCaptureNotice({ message, className, onReload }: { readonly message: string; readonly className: string | undefined; readonly onReload: () => void }) {
  return <span className={className} role="alert">{message} <button type="button" onClick={onReload}>Reload live</button></span>;
}
