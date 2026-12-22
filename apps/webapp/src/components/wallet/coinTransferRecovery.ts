export function isTransferAccessFailure(error: unknown): boolean {
  return typeof error === "object" && error !== null && "status" in error && [401, 403, 404].includes(Number(error.status));
}
