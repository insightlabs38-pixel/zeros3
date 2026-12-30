#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4118/out/qualification.exit || exit 0
test "$(cat studies/4099/out/qualification.exit)" = 0
test "$(cat studies/4110/out/qualification.exit)" = 0
if ! python -c 'import pysam;assert pysam.__version__=="0.24.1"' >/dev/null;then mkdir -p "$base/zs-pysam4097-vendor";python -m pip install --disable-pip-version-check --no-deps --target "$base/zs-pysam4097-vendor" pysam==0.24.1;fi
w=$(mktemp -d "$TMPDIR/csi4118.XXXXXX");trap 'rm -rf "$w"' EXIT
d="$base/zs-tabix4097";mkdir -p "$d";if ! test -f "$d/dm6.ncbiRefSeq.gtf.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/genes/dm6.ncbiRefSeq.gtf.gz -o "$d/dm6.ncbiRefSeq.gtf.gz";fi
python studies/4097/experiment.py "$w/tbi" "$d/dm6.ncbiRefSeq.gtf.gz" >"$w/tbi.json";cmp studies/4097/out/result.json "$w/tbi.json"
python studies/4106/experiment.py "$w/csi" "$d/dm6.ncbiRefSeq.gtf.gz" >"$w/csi.json";cmp studies/4106/out/result.json "$w/csi.json"
python - "$w/tbi" <<'PY'
import pathlib,sys,pysam
p=pathlib.Path(sys.argv[1]);v=(p/'intervals.bed').read_bytes().splitlines(keepends=True);del v[len(v)//2];(p/'other.bed').write_bytes(b''.join(v));pysam.tabix_compress(str(p/'other.bed'),str(p/'other.bed.gz'),force=True);pysam.tabix_index(str(p/'other.bed.gz'),preset='bed',force=True)
PY
export ZS4118_TBI="$w/tbi" ZS4118_CSI="$w/csi"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4099/parent.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4099/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4110/out/candidate.patch)
blob=$(cat studies/4110/out/final-engine.txt)
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4118/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4118 '^(TestBacklogNativeTabixBEDCompatibility4118|TestBacklogNativeCSIBED4118|TestBacklogNativeTabixLineBorrow4118)$' producer_guard235_test.go owner_helpers1467_test.go studies/4118/out
