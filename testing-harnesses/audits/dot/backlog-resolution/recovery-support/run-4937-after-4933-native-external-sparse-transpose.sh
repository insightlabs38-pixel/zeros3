#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4937/out/qualification.exit || exit 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
test "$(cat studies/4937/out/preflight.exit)" = 0
test "$(cat studies/4933/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/sparse4937.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS3358_ROOT="$w/tfidf" ZS4926_ROOT="$w/real" ZS4919_ROOT="$w/mutation"
python studies/4933/acquire.py "$base/zs-sparse3345"
python studies/3358/producer.py "$base/zs-sparse3345" "$ZS3358_ROOT" >"$w/tfidf.json";cmp studies/3358/out/source.json "$w/tfidf.json"
python studies/4926/restore.py "$ZS4926_ROOT";python studies/4919/restore.py "$ZS4919_ROOT"
python studies/4933/reference.py "$ZS3358_ROOT" "$ZS4926_ROOT" "$ZS4919_ROOT" > "$w/receipt.json";cmp studies/4933/out/reference.json "$w/receipt.json"
python studies/4935/reference.py "$ZS3358_ROOT" "$ZS4926_ROOT" "$ZS4919_ROOT" > "$w/transpose.json";cmp studies/4935/out/reference.json "$w/transpose.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4933/out/candidate.patch)
blob=$(cat studies/4933/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4937/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4937 '^TestSparseFloatArchiveExternalTranspose(4937|Limits4937)$' producer_guard235_test.go owner_helpers1467_test.go studies/4937/out
