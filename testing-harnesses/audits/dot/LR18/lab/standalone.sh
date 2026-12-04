#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2
export GOCACHE="$cache" GOMAXPROCS=4 LR18_NATIVE_WIRES="$here/native-wires"
mkdir -p native-standalone-check
cp zeros3.go go.mod lr18_full_test.go native-standalone-check/
(
 cd native-standalone-check
 git apply --check ../patches/projection-standalone.patch
 git apply ../patches/projection-standalone.patch
 cmp zeros3.go ../variants-standalone
 "$go" test -v -run '^TestLR18FullProof$' . >../raw/standalone-focused.log 2>&1
)
cmp <(grep '^LR18WIRE ' raw/wire-baseline.log) <(grep '^LR18WIRE ' raw/standalone-focused.log)
"$go" test -v -run '^TestLR18DispatchPrettyFallback$' . >raw/pretty-fallback.log 2>&1
