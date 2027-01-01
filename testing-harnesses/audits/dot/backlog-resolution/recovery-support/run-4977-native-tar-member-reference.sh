#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_TAR4977="$r/fixtures/tar4977"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4977/out
if test -f "$out/native-reference.exit";then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object "$base/zs-df244-planning-inputs/repo/zeros3.go")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
sha256sum -c "$out/gzip-inputs.sha256"
sha256sum -c "$out/code.sha256"
test "$(git hash-object replay4977/zeros3.go)" = 14902a341cc24b7f53ca8765b4508069afb3ceff
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/tar4977.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay4977/zeros3.go "$w/";cp studies/4977/reference_test.go "$w/"
test "$(git hash-object owner_helpers1467_test.go)" = 3c77200d70e4c1022b2c56daecfdfaa9d0106235
cp owner_helpers1467_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -timeout 40m -run '^TestDeriveCompressedTarMemberReuse4977$' zeros3.go owner_helpers1467_test.go reference_test.go)> "$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
