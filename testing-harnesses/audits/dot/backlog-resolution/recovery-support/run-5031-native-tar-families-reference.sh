#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_TAR5030="$r/fixtures/tar5030" ZS_TAR5030_ORACLE="$r/studies/5030/out/sources.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5031/out
if test -f "$out/native-reference.exit";then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
sha256sum -c "$out/code.sha256"
test "$(git hash-object replay5031/zeros3.go)" = "$(cat "$out/instrumented-engine.txt")"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/tar5031.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay5031/zeros3.go "$w/";cp studies/5031/reference_test.go "$w/"
test "$(git hash-object owner_helpers1467_test.go)" = 3c77200d70e4c1022b2c56daecfdfaa9d0106235
cp owner_helpers1467_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -timeout 40m -run '^TestDeriveTarFamily5031$' zeros3.go owner_helpers1467_test.go reference_test.go)> "$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
