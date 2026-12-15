type CapturePolicy = { allowsFeature: (feature: string) => boolean };

export function capturePolicyReloadNotice(
  document: unknown,
  kind: "audio" | "video",
): string | null {
  if (!document || typeof document !== "object") return null;
  const policyDocument = document as { readonly permissionsPolicy?: CapturePolicy; readonly featurePolicy?: CapturePolicy };
  const policy = policyDocument.permissionsPolicy ?? policyDocument.featurePolicy;
  if (!policy) return null;
  const feature = kind === "audio" ? "microphone" : "camera";
  try {
    if (policy.allowsFeature(feature)) return null;
  } catch {
    return null;
  }
  return `This page's permissions policy blocks your ${feature}. Reload the live page to enable it, then allow access in your browser.`;
}
