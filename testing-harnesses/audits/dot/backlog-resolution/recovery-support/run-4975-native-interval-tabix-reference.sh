#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_INTERVAL4968="$r/fixtures/interval4968" ZS_TABIX4975_OUT="$r/fixtures/native-tabix4975" PYTHONPATH="$r/fixtures/pysam4969"
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_TABIX4975_OUT"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/4975/out
if test -f "$out/native-reference.exit";then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object "$base/zs-df244-planning-inputs/repo/zeros3.go")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/interval4975.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp "$base/zs-df244-planning-inputs/repo/zeros3.go" "$w/"
cp studies/4975/reference_test.go studies/4975/reference_impl.go "$w/"
test "$(git hash-object owner_helpers1467_test.go)" = 3c77200d70e4c1022b2c56daecfdfaa9d0106235
cp owner_helpers1467_test.go "$w/"
go version > "$out/go-version.txt"
set +e
(cd "$w";go test -v -run '^TestIntervalTabixReference(Layouts)?4975$' zeros3.go owner_helpers1467_test.go reference_impl.go reference_test.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit"
if test "$rc" = 0;then python studies/4975/verify.py "$ZS_TABIX4975_OUT" > "$out/external-reference.jsonl" 2>"$out/external-reference-error.txt";rc=$?;echo "$rc" >"$out/external-reference.exit";fi
exit "$rc"
