#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go"
mkdir -p "$GOCACHE" "$TMPDIR"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4993/out
if test -f "$out/native-reference.exit";then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object "$base/zs-df244-planning-inputs/repo/zeros3.go")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
sha256sum -c "$out/code.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/feed4993.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp "$base/zs-df244-planning-inputs/repo/zeros3.go" "$w/";cp studies/4993/reference_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -run '^TestRootOnlyChangeFeedReference4993$' zeros3.go reference_test.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
