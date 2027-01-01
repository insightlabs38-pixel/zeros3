#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ICEBERG5053="$r/fixtures/iceberg5053/deletion-vector-parquet-data"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5053/out
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(cat studies/5047/out/qualification.exit)" = 0
test "$(git hash-object replay5047/zeros3.go)" = c8f167cb40fe561d8f55d7b07f2de8852b0e4b25
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/java-v3-5053.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay5047/zeros3.go "$w/";cp studies/5053/reference_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -timeout 15m -run '^TestJavaV3ReadReference5053$' zeros3.go reference_test.go) > "$out/native-reference.txt" 2> "$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit"
exit "$rc"
