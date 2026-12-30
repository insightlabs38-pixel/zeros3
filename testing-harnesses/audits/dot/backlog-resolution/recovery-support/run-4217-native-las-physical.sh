#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4216_INPUT="$base/zs-las4216"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4217/out/qualification.exit || exit 0
test "$(cat studies/4217/out/preflight.exit)" = 0
test "$(cat studies/4215/out/qualification.exit)" = 0
test "$(cat studies/4216/out/physical.exit)" = 0
w=$(mktemp -d "$TMPDIR/las4217.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
if ! PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" python -c 'import laspy,lazrs;assert laspy.__version__=="2.7.0"'; then bash studies/4215/acquire-wheels.sh; fi
export PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor"
export ZS4216_INPUT="$w/derived";python studies/4216/producer.py "$ZS4215_INPUT" "$ZS4216_INPUT" > "$w/derived.json";cmp studies/4216/out/result.json "$w/derived.json"
python studies/4216/physical.py "$ZS4216_INPUT" > "$w/physical.json";cmp studies/4216/out/physical.json "$w/physical.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4217/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4217 '^TestBacklogNativeLASPhysical4217$' producer_guard235_test.go owner_helpers1467_test.go studies/4217/out
