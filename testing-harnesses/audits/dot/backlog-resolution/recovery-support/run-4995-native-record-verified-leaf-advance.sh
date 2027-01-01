#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4995/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
src="$base/zs-df244-planning-inputs/repo/zeros3.go"
test "$(git hash-object "$src")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
test "$(git hash-object studies/4995/owner-zeros3_df45_test.go.txt)" = 9a02db6a1c7d7f0f9a0a6da2ddec31ad8921948e
test "$(git hash-object producer_guard239_selected_test.go)" = d7693aad14f57af3974aae0b13b272167160c2c3
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$src" 3f1561c4500a972652d94a89d621b5d12eca2a33 studies/4995 '^TestRecordVerifiedLeafAdvance4995$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
