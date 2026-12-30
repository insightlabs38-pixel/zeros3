#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4949/out/qualification.exit || exit 0
test "$(cat studies/4934/out/qualification.exit)" = 0
test "$(cat studies/4949/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/tri4949.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4942_ROOT="$w/small" ZS4946_ROOT="$w/wide"
python studies/4933/acquire.py "$base/zs-sparse3345";python studies/3358/producer.py "$base/zs-sparse3345" "$w/tfidf" >"$w/tfidf.json";cmp studies/3358/out/source.json "$w/tfidf.json"
python studies/4942/producer.py "$w/tfidf" "$ZS4942_ROOT" >"$w/small.json";cmp studies/4942/out/source.json "$w/small.json"
python studies/4946/producer.py "$w/tfidf" "$ZS4946_ROOT" >"$w/wide.json";cmp studies/4946/out/source.json "$w/wide.json"
python studies/4949/reference.py "$ZS4942_ROOT" "$ZS4946_ROOT" >"$w/ref.json";cmp studies/4949/out/reference.json "$w/ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4933 4934;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4934/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4949/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4949 '^TestSparseTriangleTile(Archive4949|Limits4949|VerifiedView4949)$' producer_guard235_test.go owner_helpers1467_test.go studies/4949/out
