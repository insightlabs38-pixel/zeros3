#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4940/out/qualification.exit || exit 0
test "$(cat studies/4937/out/qualification.exit)" = 0
test "$(cat studies/4940/out/preflight.exit)" = 0
test "$(cat studies/4940/out/external-preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/mm4940.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4939_ROOT="$w/input" ZS4940_EXPORT="$w/export"
python studies/4933/acquire.py "$base/zs-sparse3345"
python studies/3358/producer.py "$base/zs-sparse3345" "$w/tfidf" >"$w/tfidf.json";cmp studies/3358/out/source.json "$w/tfidf.json"
python studies/4939/producer.py "$w/tfidf" "$ZS4939_ROOT" >"$w/mm.json";cmp studies/4939/out/source.json "$w/mm.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4933 4937;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4937/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4940/materialize.py "$w/zeros3.go"
if test -f studies/4940/out/native/qualification.exit;then
 test "$(cat studies/4940/out/native/qualification.exit)" = 0
 # Full native qualification already preserved; only regenerate exports
 # from the exact qualified final source if the final external gate paused.
 mkdir "$w/final";cp "$w/zeros3.go" "$w/final/zeros3.go";(cd "$w/final";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4940/out/native/candidate.patch)
 test "$(git hash-object "$w/final/zeros3.go")" = "$(cat studies/4940/out/native/final-engine.txt)"
 cp studies/4940/regression_test.go "$w/final/"
 (cd "$w/final";go test -v -run '^TestSparseFloatMatrixMarket4940$' zeros3.go regression_test.go)>studies/4940/out/external-resume.txt
else
 bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4940 '^TestSparseFloatMatrixMarket(4940|Limits4940)$' producer_guard235_test.go owner_helpers1467_test.go studies/4940/out/native
fi
set +e
python studies/4940/external.py "$ZS4940_EXPORT" >studies/4940/out/external-native.json 2>studies/4940/out/external-native-error.txt
x=$?;set -e;echo "$x" >studies/4940/out/external-native.exit;test "$x" = 0;cmp studies/4940/out/external-native.json studies/4940/out/external-reference.json
# Publish outer receipt only after both engine and independent SciPy gates.
for f in studies/4940/out/native/*;do test "$(basename "$f")" = qualification.exit || cp "$f" studies/4940/out/;done
echo 0 >studies/4940/out/qualification.exit
