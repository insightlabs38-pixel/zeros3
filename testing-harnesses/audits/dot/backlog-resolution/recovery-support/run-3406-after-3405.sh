#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3406/out/qualification.exit;then exit 0;fi
if ! test -f studies/3405/out/qualification.exit || test "$(cat studies/3405/out/qualification.exit)" != 0;then echo 'Wait for exact qualified 3405';exit 0;fi
w=$(mktemp -d /tmp/zs-ext-projection3406.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3387/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3405/out/candidate.patch);blob=$(cat studies/3405/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-extfs-xattrs3403.sh
python studies/3406/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3406 '^TestBacklogNativeExtProjection3406$' producer_guard235_test.go owner_helpers1467_test.go studies/3406/out
