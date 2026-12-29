#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
if test "$(cat studies/3354/out/external.exit 2>/dev/null)" = 0;then exit 0;fi
if ! test -f studies/3354/out/qualification.exit || test "$(cat studies/3354/out/qualification.exit)" != 0;then echo 'Native qualification not complete';exit 0;fi
exec 9>/tmp/native-stage-0329.lock;flock 9
if ! python - "$base/zs-mm-export3354" <<'PY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1]);m=json.load(open('studies/3351/out/result.json'));assert all((p/(r['name']+'.mtx')).is_file()for r in m['receipts'])
PY
then
 w=$(mktemp -d /tmp/zs-mm-proof3354.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
 for i in 3350 3354;do (cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$i/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$i/out/final-engine.txt)";done
 bash recovery-support/restore-mm3351.sh
 bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$(cat studies/3354/out/final-engine.txt)" studies/3354 '^TestBacklogMatrixMarketNative3354$' owner_helpers1467_test.go studies/3354/export-rehydrate
fi
status=0;python studies/3354/external.py "$base/zs-mm-export3354" >studies/3354/out/external.json 2>studies/3354/out/external.log || status=$?
echo "$status" >studies/3354/out/external.exit;exit "$status"
