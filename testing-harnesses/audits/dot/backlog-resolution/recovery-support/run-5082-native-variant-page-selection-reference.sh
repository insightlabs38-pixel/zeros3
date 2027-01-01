#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5082="$r" ZS_PAGEORACLE5082="$r/studies/5082/out/oracle.jsonl" ZS_VARIANTPAIRS5082=/tmp/zs-variant5077/pairs.jsonl.gz
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5082/out
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/variant-page5082.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner243/zeros3.go "$w/";cp owner_helpers1467_test.go "$w/";cp studies/5082/reference_test.go "$w/"
go version >"$out/go-version.txt"
set +e
(cd "$w";go test -v -timeout 20m -run '^TestVariantPageSelectionReference5082$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" >"$out/native-reference.exit";exit "$rc"
