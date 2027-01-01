#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5183="$r" ZS_OUT5183=/tmp/zs-parquet5183-native
mkdir -p "$GOCACHE" "$TMPDIR" "$ZS_OUT5183"
exec 9>/tmp/native-stage-0329.lock;flock 9
out=studies/5183/out
test ! -f "$out/native-reference.exit" || test "$(cat "$out/native-reference.exit")" = 0
test "$(cat studies/5120/out/qualification.exit)" = 0;test "$(cat studies/5120/out/external.exit)" = 0
if ! test -f replay5120/zeros3.go;then
 if ! test -f replay5090/zeros3.go;then mkdir -p replay5090;cp owner247/zeros3.go replay5090/zeros3.go;(cd replay5090;patch --fuzz=0 -p1 < ../studies/5090/out/candidate.patch);fi
 test "$(git hash-object replay5090/zeros3.go)" = 686a6f66e58e9152f0fbadbeb62cbaf765be393d
 mkdir -p replay5120;cp replay5090/zeros3.go replay5120/zeros3.go;(cd replay5120;patch --fuzz=0 -p1 < ../studies/5120/out/candidate.patch)
fi
test "$(git hash-object replay5120/zeros3.go)" = 49c31776dd95a403eaa76337a8838be9cd0aed27
sha256sum -c "$out/inputs.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/parquet5183.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp replay5120/zeros3.go "$w/";cp owner_helpers1467_test.go "$w/";cp studies/5183/reference_test.go "$w/"
(cd "$w";patch --fuzz=0 -p1 < "$r/studies/5183/candidate.patch")
test "$(git hash-object "$w/zeros3.go")" = "$(cat "$out/generated-blob.txt")"
go version >"$out/go-version.txt"
if ! test -f "$out/native-reference.exit";then
 set +e
 (cd "$w";go test -v -timeout 30m -run '^TestNativeParquetTree5183$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
 rc=$?;echo "$rc" >"$out/native-reference.exit";test "$rc" = 0
fi
if ! test -f "$out/external.exit";then test -s "$ZS_OUT5183/receipt.json" || { echo "Native output not present; preserve receipt and recover only after confirmed session loss" >&2; exit 75; };cp "$ZS_OUT5183/receipt.json" "$out/receipt.json";set +e;python studies/5183/verify.py "$ZS_OUT5183" fixtures/pypi4979/events.jsonl.gz >"$out/external.jsonl" 2>"$out/external-error.txt";rc=$?;echo "$rc" >"$out/external.exit";exit "$rc";fi
exit "$(cat "$out/external.exit")"
