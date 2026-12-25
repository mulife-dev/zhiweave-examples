#!/usr/bin/env bash
set -euo pipefail

: "${ZHIWEAVE_BASE_URL:?请设置 ZHIWEAVE_BASE_URL，例如 https://<tenant>.example.com}"
: "${ZHIWEAVE_SERVICE_KEY:?请设置 ZHIWEAVE_SERVICE_KEY}"
: "${ZHIWEAVE_OPERATION:?请设置 ZHIWEAVE_OPERATION}"
: "${ZHIWEAVE_API_KEY:?请设置 ZHIWEAVE_API_KEY（sk_ 开头）}"

BASE_URL="${ZHIWEAVE_BASE_URL%/}"

curl --fail-with-body --silent --show-error \
  --request GET \
  "${BASE_URL}/api/v1/gateway/services/${ZHIWEAVE_SERVICE_KEY}/${ZHIWEAVE_OPERATION}" \
  --header "Accept: application/json" \
  --header "Authorization: ApiKey ${ZHIWEAVE_API_KEY}"
