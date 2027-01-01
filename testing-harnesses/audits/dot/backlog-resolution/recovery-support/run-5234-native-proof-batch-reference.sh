#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5234/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5204="$r" ZS_OLD_GO5204="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src" ZS_NEW_GO5204="/tmp/zs-go1275/go/src"
mkdir -p "$GOCACHE" "$TMPDIR" "$out"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
# The parent must have passed all gates. This reference changes no owner source.
test "$(cat studies/5227/out/qualification.exit)" = 0
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
export PATH="/tmp/zs-go1275/go/bin:$PATH"
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/source.sha256"
go version >"$out/go-version.txt"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/native-batch5234.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner251/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 < "$r/studies/5227/out/candidate.patch") >"$out/apply.txt"
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/5227/out/final-engine.txt)"
git hash-object "$w/zeros3.go" >"$out/parent-engine.txt"
sha256sum "$w/zeros3.go" >>"$out/parent-engine.txt"
cp owner_helpers1467_test.go studies/5227/regression_test.go studies/5234/reference_test.go "$w/"
python studies/5234/hook.py studies/5227/large_holdout_test.go "$w/large_holdout_test.go"
set +e
(cd "$w";go test -v -timeout 20m -run '^TestNativeProofBatch5234$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" >"$out/native-reference.exit";exit "$rc"
