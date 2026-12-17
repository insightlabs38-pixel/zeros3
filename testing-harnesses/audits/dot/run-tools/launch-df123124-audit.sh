#!/bin/bash
# Freeze the whole controller before it waits for the queue lock. The
# controller in turn freezes each selected stage launcher before execution.
set -euo pipefail
cd "$(dirname "$0")/.."
source=run-tools/resume-df123124-audit.sh
[[ -f "$source" && ! -L "$source" ]]
snap="$(mktemp /tmp/zeros3-df123124-controller.XXXXXX.sh)"
trap 'rm -f -- "$snap"' EXIT
cp -- "$source" "$snap"
bash -n "$snap"
grep -Fq '9ad1f5781e42094dc7573beacee8df0a469fac7a' "$snap"
bash -c 'snapshot="$1"; shift; source "$snapshot"' "$source" "$snap" "$@"
