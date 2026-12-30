#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4216_INPUT="$base/zs-las4216"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4236/out/qualification.exit || exit 0
test "$(cat studies/4217/out/qualification.exit)" = 0
test "$(cat studies/4236/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/lazlayers4236.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
if ! PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" python -c 'import laspy,lazrs;assert laspy.__version__=="2.7.0"'; then bash studies/4215/acquire-wheels.sh; fi
export PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor"
export ZS4216_INPUT="$w/derived";python studies/4216/producer.py "$ZS4215_INPUT" "$ZS4216_INPUT" > "$w/derived.json";cmp studies/4216/out/result.json "$w/derived.json"
export ZS4219_INPUT="$base/zs-copc4219"
bash studies/4219/acquire.sh "$ZS4219_INPUT" > "$w/autzen.sha256";cmp studies/4219/out/source.sha256 "$w/autzen.sha256"
python studies/4235/reference.py "$ZS4215_INPUT" "$ZS4216_INPUT" "$ZS4219_INPUT" > "$w/layers.json";cmp studies/4235/out/result.json "$w/layers.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/4217/out/candidate.patch)
blob=$(cat studies/4217/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4236/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4236 '^TestBacklogNativeLAZLayerLayout4236$' producer_guard235_test.go owner_helpers1467_test.go studies/4236/out
