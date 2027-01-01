#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS4942_ROOT="$r/fixtures/mm4942" ZS4946_ROOT="$r/fixtures/mm4946"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4997/out
if test -f "$out/native-reference.exit";then exit "$(cat "$out/native-reference.exit")";fi
test "$(cat studies/4949/out/qualification.exit)" = 0
test "$(cat studies/4949/out/final-engine.txt)" = c0f4c38374ab1800639b49e71c5d56c8a20fa333
test "$(cat fixtures/mm4939/replay.exit)" = 0
sha256sum -c "$out/code.sha256"
test "$(git hash-object replay4997/zeros3.go)" = f9a08115dc6b8b3a65e314db3535c3eb1828c7f9
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/triangle4997.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay4997/zeros3.go "$w/";cp studies/4997/reference_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -run '^TestTriangleProofCacheTight4997$' zeros3.go reference_test.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
