#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5206="$r" ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go"
mkdir -p "$GOCACHE" "$TMPDIR";exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5206/out;test "$(cat studies/5187/out/qualification.exit)" = 0;test "$(cat studies/5205/out/reference.exit)" = 0;test "$(cat studies/5206/out/portable.exit)" = 0
if ! test -f replay5141/zeros3.go;then mkdir -p replay5141;cp owner247/zeros3.go replay5141/zeros3.go;(cd replay5141;patch --fuzz=0 -p1 < ../studies/5141/out/candidate.patch);fi
test "$(git hash-object replay5141/zeros3.go)" = 7c384b52bbbc49550602dde879e97b9899482a2f
if ! test -f replay5171/zeros3.go;then mkdir -p replay5171;cp replay5141/zeros3.go replay5171/zeros3.go;(cd replay5171;patch --fuzz=0 -p1 < ../studies/5171/out/candidate.patch);fi
test "$(git hash-object replay5171/zeros3.go)" = be4b74189e6346e6ba6d191fbd1f6e3bc2eb9658
work=$(mktemp -d /tmp/zs-5206-parent.XXXXXX);trap 'rm -rf "$work"' EXIT;cp replay5171/zeros3.go "$work/zeros3.go";patch --fuzz=0 -p1 -d "$work" < studies/5187/out/candidate.patch
test "$(git hash-object "$work/zeros3.go")" = b2d30e1dbf33f9a0c2f39d3c66e5424358dea0f1
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$work/zeros3.go" b2d30e1dbf33f9a0c2f39d3c66e5424358dea0f1 studies/5206 '^TestInventoryAppend(Native|CLIHelper)5206$' producer_guard239_selected_test.go owner_helpers1467_test.go "$out"
