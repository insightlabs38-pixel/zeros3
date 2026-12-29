#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3748/out/qualification.exit;then exit 0;fi
test -f studies/3502/out/qualification.exit && test "$(cat studies/3502/out/qualification.exit)" = 0 || exit 0
w=$(mktemp -d "$TMPDIR/verity3748.XXXXXX");trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3502/out/candidate.patch);blob=$(cat studies/3502/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
test "$(cat studies/3584/out/qualification.exit)" = 0
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3584/out/candidate.patch)
blob=$(cat studies/3584/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-fsverity3499.sh
bash recovery-support/restore-composefs3503.sh
d="$base/zs-fsverity3499";mkdir -p "$d/source"
python - "$d" <<'PY'
import pathlib,json,sys,subprocess
d=pathlib.Path(sys.argv[1]);seen=set()
for x in json.load(open('studies/3499/out/result.json'))['rows']:
 if x['name'] in seen:continue
 seen.add(x['name']);dst=d/'source'/x['name']
 if not dst.exists():subprocess.run(['cp','--sparse=always',x['source'],str(dst)],check=True)
PY
if ! test -f "$d/source/dense-copy";then cp --sparse=never "$base/zs-composefs3503/objects/b6/58077dffa6cd833dc9dab1f96e5c62b8ff236be7668270bcb72487eca23b7c" "$d/source/dense-copy";fi
python studies/3748/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3748 '^TestBacklogFSVerityRun3748$' producer_guard235_test.go owner_helpers1467_test.go studies/3748/out
