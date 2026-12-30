#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4098/out/qualification.exit || exit 0
test "$(cat studies/4097/out/reference.exit)" = 0
if ! python -c 'import pysam;assert pysam.__version__=="0.24.1"' >/dev/null;then mkdir -p "$base/zs-pysam4097-vendor";python -m pip install --disable-pip-version-check --no-deps --target "$base/zs-pysam4097-vendor" pysam==0.24.1;fi
w=$(mktemp -d "$TMPDIR/tabix4098.XXXXXX");trap 'rm -rf "$w"' EXIT
d="$base/zs-tabix4097";mkdir -p "$d";if ! test -f "$d/dm6.ncbiRefSeq.gtf.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/genes/dm6.ncbiRefSeq.gtf.gz -o "$d/dm6.ncbiRefSeq.gtf.gz";fi
python studies/4097/experiment.py "$w/input" "$d/dm6.ncbiRefSeq.gtf.gz" >"$w/manifest.json";cmp studies/4098/out/manifest.json "$w/manifest.json"
export ZS4098_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4098 '^TestBacklogNativeTabixProof4098$' owner_helpers1467_test.go studies/4098/out
