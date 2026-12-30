#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4263_INPUT="$base/zs-wave4263" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4266/out/qualification.exit || exit 0
test "$(cat studies/4264/out/qualification.exit)" = 0
test "$(cat studies/4266/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/laswave4266.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
if ! PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" python -c 'import laspy,lazrs;assert laspy.__version__=="2.7.0"'; then bash studies/4215/acquire-wheels.sh; fi
export PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" ZS4263_DERIVED="$w/derived"
python studies/4263/acquire.py "$ZS4263_INPUT" > "$w/wave-source.json";cmp studies/4263/out/source.json "$w/wave-source.json"
python studies/4263/reference.py "$ZS4263_INPUT" "$ZS4215_INPUT/laspy" "$ZS4263_DERIVED" > "$w/wave.json";cmp studies/4263/out/result.json "$w/wave.json"
python studies/4266/reference.py "$ZS4263_INPUT" > "$w/batch.json";cmp studies/4266/out/reference.json "$w/batch.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/4217/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/4264/out/candidate.patch)
blob=$(cat studies/4264/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4266/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4266 '^TestBacklogNativeLASWaveBatch4266$' producer_guard235_test.go owner_helpers1467_test.go studies/4266/out
