#!/usr/bin/env bash
set -euo pipefail

test "$ARM_CLIENT_ID" = "$EXPECTED_CLIENT_ID"
test "$PLAN_CLIENT_ID" != "$APPLY_CLIENT_ID"
test -n "$PLAN_CLIENT_ID" && test -n "$APPLY_CLIENT_ID"
[[ "$STATE_ACCOUNT" =~ ^[a-z0-9]{3,24}$ ]]
[[ "$STATE_CONTAINER" =~ ^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$ ]]
[[ "$STATE_RESOURCE_GROUP" =~ ^[A-Za-z0-9_.()-]{1,90}$ ]]
python3 .github/scripts/azure-apps-bootstrap.py validate
printf '%s' "$GH_TOKEN" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
python3 .github/scripts/azure-apps-bootstrap.py verify-images

dir=infra/azure/apps-staging
plan="$RUNNER_TEMP/nantty-apps-bootstrap.tfplan"
terraform -chdir="$dir" init -input=false -lockfile=readonly \
  -backend-config="storage_account_name=$STATE_ACCOUNT" \
  -backend-config="container_name=$STATE_CONTAINER" \
  -backend-config="resource_group_name=$STATE_RESOURCE_GROUP" \
  -backend-config="key=nantty-azure-apps-staging.tfstate" > /dev/null
terraform -chdir="$dir" plan -input=false -no-color -out="$plan" > /dev/null
digest=$(terraform -chdir="$dir" show -json "$plan" | python3 .github/scripts/azure-apps-bootstrap.py plan)
if [ "$1" = plan ]; then
  echo "Create-only plan digest: $digest"
  echo "digest=$digest" >> "$GITHUB_OUTPUT"
elif [ "$1" = apply ]; then
  test "$APPLY_AUTHORIZATION" = authorize-azure-staging-bootstrap
  test "$digest" = "$EXPECTED_DIGEST"
  terraform -chdir="$dir" apply -input=false "$plan" > /dev/null
  echo "Approved create-only staging plan applied"
else
  exit 1
fi
