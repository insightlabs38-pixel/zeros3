#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4240/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/lazhistory4240.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
if ! PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" python -c 'import laspy,lazrs;assert laspy.__version__=="2.7.0"'; then bash studies/4215/acquire-wheels.sh; fi
export PYTHONPATH="$ZS4215_INPUT/vendor:$base/zs-array2093-vendor" ZS4239_INPUT="$w/producer"
python studies/4239/producer.py "$ZS4215_INPUT" "$ZS4239_INPUT" > "$w/manifest.json";cmp studies/4239/out/result.json "$w/manifest.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4240 '^TestBacklogNativeLAZHistoryCuts4240$' owner_helpers1467_test.go studies/4240/out
