#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=4
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4932/out/reference.exit || exit 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
test "$(cat studies/4932/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/sparse4932.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS3358_ROOT="$w/tfidf" ZS4926_ROOT="$w/real" ZS4919_ROOT="$w/mutation"
# Recreate authentic full source if pinned source remains available; producer
# checks original archive identity and prior exact sklearn output.
python studies/3358/producer.py "$base/zs-sparse3345" "$ZS3358_ROOT" >"$w/tfidf.json";cmp studies/3358/out/source.json "$w/tfidf.json"
python studies/4926/restore.py "$ZS4926_ROOT";python studies/4919/restore.py "$ZS4919_ROOT"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";cp studies/4932/reference_test.go "$w/"
set +e
(cd "$w";go test -v -run '^TestSparseNativeCoordinate4932$' zeros3.go reference_test.go)>studies/4932/out/reference.txt 2>studies/4932/out/reference-error.txt
x=$?;set -e;echo "$x" >studies/4932/out/reference.exit;exit "$x"
