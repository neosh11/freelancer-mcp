#!/usr/bin/env bash
set -euo pipefail

if [[ -z "${FREELANCER_PAT:-}" && -z "${FLN_PAT:-}" && -z "${FREELANCER_OAUTH_TOKEN:-}" && -z "${FLN_OAUTH_TOKEN:-}" ]]; then
  echo "Set FREELANCER_PAT (or FLN_PAT) before running this script."
  exit 1
fi

export FREELANCER_BASE_URL="${FREELANCER_BASE_URL:-https://www.freelancer-sandbox.com}"

echo "Running live Freelancer sandbox client-ops smoke test against ${FREELANCER_BASE_URL}"
go test -tags integration ./internal/user -run TestSandboxClientLifecycleSmoke -count=1 -v
