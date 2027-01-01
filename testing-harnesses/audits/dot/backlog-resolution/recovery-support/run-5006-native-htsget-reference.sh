#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_HTSGET5005="$r/fixtures/htsget5005" ZS_HTSGET5006="$r/fixtures/native-htsget5006" ZS_HTSGET_ORACLE="$r/studies/5005/out/reference.jsonl"
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_HTSGET5006"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5006/out
if test -f "$out/native-reference.exit"; then exit "$(cat "$out/native-reference.exit")";fi
test "$(git hash-object "$base/zs-df244-planning-inputs/repo/zeros3.go")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/htsget5006.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp "$base/zs-df244-planning-inputs/repo/zeros3.go" "$w/"
cp studies/5006/reference_test.go "$w/"
test "$(git hash-object owner_helpers1467_test.go)" = 3c77200d70e4c1022b2c56daecfdfaa9d0106235
cp owner_helpers1467_test.go "$w/"
go version > "$out/native-go-version.txt"
set +e
(cd "$w"; go test -v -run '^TestNativeHtsgetReference5006$' zeros3.go owner_helpers1467_test.go reference_test.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" > "$out/native-reference.exit";if test "$rc" != 0;then exit "$rc";fi
PYTHONPATH="$r/fixtures/htsget5005/client026:$r/fixtures/pysam4969" python studies/5006/external.py "$ZS_HTSGET5005" "$ZS_HTSGET5006" > "$out/external-reference.jsonl" 2>"$out/external-reference-error.txt"
rc=$?;echo "$rc" > "$out/external-reference.exit";exit "$rc"
