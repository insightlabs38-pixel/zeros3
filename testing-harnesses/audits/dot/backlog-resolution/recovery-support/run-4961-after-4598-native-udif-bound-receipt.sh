#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4961/out/qualification.exit || exit 0
test "$(cat studies/4598/out/qualification.exit)" = 0
test "$(cat studies/4596/out/qualification.exit)" = 0
test "$(cat studies/4961/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/udif4961.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4583_INPUT="$base/zs-hfs4583" ZS4597_INPUT="$w/control" PYTHONPATH="$base/zs-modi4587/vendor"
python studies/4583/acquire.py "$ZS4583_INPUT" >"$w/acquire1.txt";cmp studies/4583/out/acquire.txt "$w/acquire1.txt"
python studies/4587/acquire.py "$base/zs-modi4587" >"$w/acquire2.txt";cmp studies/4587/out/acquire.txt "$w/acquire2.txt"
python studies/4588/reference.py "$ZS4583_INPUT" "$w/virtual" >"$w/4588.json";cmp studies/4588/out/result.json "$w/4588.json"
python studies/4589/reference.py "$ZS4583_INPUT" "$w/virtual" >"$w/4589.json";cmp studies/4589/out/result.json "$w/4589.json"
python studies/4597/producer.py "$ZS4583_INPUT" "$ZS4597_INPUT" >"$w/control.json";cmp studies/4597/out/result.json "$w/control.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4596 4598;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4598/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4961/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4961 '^TestUDIF(Directory4596|ReaderAt4598|Receipt4961|SourceSpan4961)$' producer_guard235_test.go owner_helpers1467_test.go studies/4961/out
