#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
. ./run_phase.sh
. ./run_build_phase.sh
d="$(mktemp -d)"; trap 'rm -rf -- "$d"' EXIT
mkdir "$d"/{bin,checkout-a,checkout-b}
export RECEIPT_CALLS="$d/calls" PATH="$d/bin:$PATH" AUDIT_INPUT_KEY=engine-a
cat >"$d/bin/go" <<'MOCK'
#!/bin/bash
set -e
[[ "$1" == build && "$2" == -o && "$4" == . && "$GOOS" == linux && "$CGO_ENABLED" == 0 ]]
printf '%s\n' "$GOARCH" >>"$RECEIPT_CALLS"
printf '%s\n' "compiled $GOARCH" >"$3"
MOCK
chmod 700 "$d/bin/go"
AUDIT_BUILD_TMP="$d/checkout-a" audit_linux_build_phase amd64 "$d/amd64.log"
test -s "$d/checkout-a/zeros3-amd64"
rm -rf -- "$d/checkout-a"
AUDIT_BUILD_TMP="$d/checkout-b" audit_linux_build_phase amd64 "$d/amd64.log"
test ! -e "$d/checkout-b/zeros3-amd64"
test "$(cat "$RECEIPT_CALLS")" = amd64
AUDIT_BUILD_TMP="$d/checkout-b" audit_linux_build_phase arm64 "$d/arm64.log"
test -s "$d/checkout-b/zeros3-arm64"
AUDIT_INPUT_KEY=engine-b AUDIT_BUILD_TMP="$d/checkout-b" audit_linux_build_phase amd64 "$d/amd64.log"
test -s "$d/checkout-b/zeros3-amd64"
printf '%s\n' amd64 arm64 amd64 | cmp - "$RECEIPT_CALLS"
echo 'PASS: directory-only changes reuse build checks; architecture and engine identity do not'
