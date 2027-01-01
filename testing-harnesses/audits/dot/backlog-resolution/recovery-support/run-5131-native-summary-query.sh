#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5131="$r"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5131/out
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5116/out/qualification.exit)" = 0
if ! test -f replay5116/zeros3.go;then mkdir -p replay5116;cp owner247/zeros3.go replay5116/zeros3.go;(cd replay5116;patch -p1 < ../studies/5116/out/candidate.patch);fi
test "$(git hash-object replay5116/zeros3.go)" = "$(cat "$out/parent-prefix.txt")"
test "$(git hash-object studies/5131/native.patch)" = "$(cat "$out/patch-blob.txt")"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh replay5116/zeros3.go f3605355720e414ed8d9a04ce1795bd587477817 studies/5131 '^TestTypedSummaryQuery5131$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
