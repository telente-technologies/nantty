#!/usr/bin/env bash
set -euo pipefail
script=.github/scripts/validateStagingConfig.sh
expect_failure() {
  if "$@" >/dev/null 2>&1; then
    echo "Expected validation to fail." >&2
    exit 1
  fi
}
env CONFIGURED_REGION=eu-north-1 STAGING_ACCOUNT_ID=123456789012 bash "$script" repository
env CONFIGURED_REGION=eu-north-1 STAGING_ACCOUNT_ID=123456789012 EXPECTED_ACCOUNT_ID=123456789012 bash "$script" deploy
expect_failure env CONFIGURED_REGION=us-east-1 STAGING_ACCOUNT_ID=123456789012 bash "$script" repository
expect_failure env CONFIGURED_REGION=eu-north-1 STAGING_ACCOUNT_ID=invalid bash "$script" repository
expect_failure env CONFIGURED_REGION=eu-north-1 STAGING_ACCOUNT_ID=123456789012 EXPECTED_ACCOUNT_ID=210987654321 bash "$script" deploy
expect_failure env CONFIGURED_REGION=eu-north-1 STAGING_ACCOUNT_ID=123456789012 EXPECTED_ACCOUNT_ID= bash "$script" deploy
