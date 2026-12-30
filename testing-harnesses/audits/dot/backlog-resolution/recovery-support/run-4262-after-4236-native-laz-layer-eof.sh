#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4262/out/qualification.exit || exit 0
test "$(cat studies/4236/out/qualification.exit)" = 0
test "$(cat studies/4262/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/lazlayereof4262.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
if ! PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" python -c 'import laspy,lazrs;assert laspy.__version__=="2.7.0"'; then bash studies/4215/acquire-wheels.sh; fi
export PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" ZS4216_INPUT="$w/derived" ZS4260_INPUT="$w/eof"
python studies/4216/producer.py "$ZS4215_INPUT" "$ZS4216_INPUT" > "$w/derived.json";cmp studies/4216/out/result.json "$w/derived.json"
python studies/4260/reference.py "$ZS4215_INPUT" "$ZS4216_INPUT" "$ZS4260_INPUT" > "$w/eof.json";cmp studies/4260/out/result.json "$w/eof.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4217 4236;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4236/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4262/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4262 '^TestBacklogNativeLAZLayerEOF4262$' producer_guard235_test.go owner_helpers1467_test.go studies/4262/out
