#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3340/out/qualification.exit;then exit 0;fi
for i in 3328 3339;do if ! test -f studies/$i/out/qualification.exit || test "$(cat studies/$i/out/qualification.exit)" != 0;then echo "Wait for exact qualified $i";exit 0;fi;done
w=$(mktemp -d /tmp/zs-plane-query3340.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for i in 3312 3317 3326 3328;do (cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$i/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$i/out/final-engine.txt)";done
# Required second independent dependency only. Check exact accepted code
# against owner-only final source then append this unchanged code to #686.
p=$(mktemp -d /tmp/zs-plane-base3340.XXXXXX);trap 'rm -rf "$w" "$p"' EXIT;cp /tmp/zs-base235/zeros3.go "$p/zeros3.go";(cd "$p";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3339/out/candidate.patch);test "$(git hash-object "$p/zeros3.go")" = "$(cat studies/3339/out/final-engine.txt)"
python - "$p/zeros3.go" "$w/zeros3.go" <<'PY'
import pathlib,sys,subprocess
a=pathlib.Path(sys.argv[1]).read_text();p=pathlib.Path(sys.argv[2]);prefix='// VectorPlaneSpec describes a dense, canonical finite-vector value stream.';assert a.count(prefix)==1 and prefix not in p.read_text()
body=a[a.index(prefix):];p.write_text(p.read_text()+'\n'+body)
subprocess.check_call(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)])
assert p.read_text()[p.read_text().index(prefix):]==body
PY
blob=$(git hash-object "$w/zeros3.go");mkdir -p studies/3340/out;printf '%s\n' "$blob" > studies/3340/out/dependency-engine.txt
bash recovery-support/restore-raw3337.sh
python studies/3340/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3340 '^TestBacklogVerifiedPlaneQuery3340$' producer_guard235_test.go owner_helpers1467_test.go studies/3340/out
