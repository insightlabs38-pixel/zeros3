#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3800/out/qualification.exit;then exit 0;fi
test "$(cat studies/3764/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/dirty3800.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3764/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3764/out/final-engine.txt)"
python studies/3800/instrument.py "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3800/instrument.patch)
blob=$(git hash-object "$w/zeros3.go");echo "$blob" >studies/3800/out/instrument-engine.txt
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3747
# Reference harness copies only regression_test.go, append the exact stock
# oracle to a temporary source in the private stage via the normal helper arg.
# The two import blocks cannot be concatenated; merge the declarations instead.
python - "$w" <<'PY'
import pathlib,sys
w=pathlib.Path(sys.argv[1]);a=pathlib.Path('owner_helpers1467_test.go').read_text();b=pathlib.Path('studies/3800/stock_oracle_test.go').read_text()
# Stock oracle only uses io, which existing owner helper already imports.
assert '"io"' in a
i=b.index('func (w *VolumeWriter) readAtStock3764');(w/'owner-extra_test.go').write_text(a+'\n'+b[i:])
PY
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3800 '^TestBacklogNativeDirtyReadAttribution3800$' "$w/owner-extra_test.go" studies/3800/out
