#!/usr/bin/env bash
# Resume only interrupted work after confirming the old root is not running.
# All studies independent; no cumulative application.
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH"
export GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
source=/tmp/zs-base235/zeros3.go
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object "$source")" = "$blob"
# Use a single active native worker. Do not launch if its lease is held.
exec 9>/tmp/native-stage-0329.lock
flock -n 9 || { echo "Existing native worker owns lock, do not duplicate"; exit 0; }
run(){
 local n=$1 kind=$2 re=$3
 local dir=studies/$n
 if test -f "$dir/out/qualification.exit"; then
  echo "Study $n already has terminal receipt $(cat "$dir/out/qualification.exit"); preserve, no repeat"; return
 fi
 # Preserve incomplete output rather than overwrite it.
 if test -d "$dir/out"; then mv "$dir/out" "$dir/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
 if test "$kind" = native; then
  bash recovery-support/qualify-independent.sh "$source" "$blob" "$dir" "$re" producer_guard235_test.go owner_helpers1467_test.go "$dir/out" || true
 else
  bash recovery-support/qualify-reference.single-20261226T1617.sh "$source" "$blob" "$dir" "$re" owner_helpers1467_test.go "$dir/out" || true
 fi
}
run 2648 native '^TestBacklog(EquivalentPinOutcome|OptimizerOutcome)2648$'
run 2649 native '^TestBacklogNativeSealedMerge2649$'
run 2650 ref '^TestBacklogCRCOnlyMixed2650$'
run 2651 ref '^TestBacklogSelectedIndexLifetime2651$'
run 2652 ref '^TestBacklogNativeNegativePair2652$'
run 2653 ref '^TestBacklogManagedBackupProcessCuts2653$'
