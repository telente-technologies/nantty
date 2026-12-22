#!/usr/bin/env bash
set -euo pipefail

case "${1:-}" in
  repository|deploy) ;;
  *) echo "Expected repository or deploy validation mode." >&2; exit 1 ;;
esac

if [[ "${CONFIGURED_REGION:-}" != "eu-north-1" ]]; then
  echo "::error::AWS_REGION must be eu-north-1."
  exit 1
fi
if [[ ! "${STAGING_ACCOUNT_ID:-}" =~ ^[0-9]{12}$ ]]; then
  echo "::error::AWS_ACCOUNT_ID_STAGING must be a 12-digit project ID."
  exit 1
fi
if [[ "$1" == deploy && "${STAGING_ACCOUNT_ID}" != "${EXPECTED_ACCOUNT_ID:-}" ]]; then
  echo "::error::Staging environment must match the repository staging project."
  exit 1
fi
