#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-pysam4097-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4099/out/qualification.exit || exit 0
test "$(cat studies/4098/out/qualification.exit)" = 0
test "$(git hash-object studies/4099/parent.patch)" = a2824f89f192c14366d035e4fe743e1ed01aff51
if ! python -c 'import pysam;assert pysam.__version__=="0.24.1"' >/dev/null;then mkdir -p "$base/zs-pysam4097-vendor";python -m pip install --disable-pip-version-check --no-deps --target "$base/zs-pysam4097-vendor" pysam==0.24.1;fi
w=$(mktemp -d "$TMPDIR/tabix4099.XXXXXX");trap 'rm -rf "$w"' EXIT
d="$base/zs-tabix4097";mkdir -p "$d";if ! test -f "$d/dm6.ncbiRefSeq.gtf.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/dm6/bigZips/genes/dm6.ncbiRefSeq.gtf.gz -o "$d/dm6.ncbiRefSeq.gtf.gz";fi
python studies/4097/experiment.py "$w/input" "$d/dm6.ncbiRefSeq.gtf.gz" >"$w/manifest.json";cmp studies/4099/out/manifest.json "$w/manifest.json"
# A distinct valid index from a controlled omitted-row source, used only as
# a wrong source-binding refusal control.
python - "$w/input" <<'PY'
import pathlib,sys,pysam
p=pathlib.Path(sys.argv[1]);v=(p/'intervals.bed').read_bytes().splitlines(keepends=True);del v[len(v)//2];(p/'other.bed').write_bytes(b''.join(v));pysam.tabix_compress(str(p/'other.bed'),str(p/'other.bed.gz'),force=True);pysam.tabix_index(str(p/'other.bed.gz'),preset='bed',force=True)
PY
export ZS4099_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4099/parent.patch)
blob=aa490afacb86984970cf62fbebf867d622c56f02
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4099/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4099 '^TestBacklogNativeTabixBED4099$' producer_guard235_test.go owner_helpers1467_test.go studies/4099/out
