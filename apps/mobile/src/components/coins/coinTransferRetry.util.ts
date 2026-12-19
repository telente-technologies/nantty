import { ApiError } from "@/errors/api.error";

export const isCoinTransferFeeChanged = (error: unknown) =>
  error instanceof ApiError && error.code === "COIN_TRANSFER_FEE_CHANGED";

export const isDefinitiveCoinTransferRejection = (error: unknown) =>
  // Authentication/authorization middleware can reject a retry before it
  // reaches idempotency lookup; that does not prove the original write failed.
  error instanceof ApiError && [400, 402, 404, 422].includes(error.status);
