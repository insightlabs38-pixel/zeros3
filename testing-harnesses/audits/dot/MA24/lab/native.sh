#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
phase=$3
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p logs
if [[ "$phase" == build ]];then
  for arm in native-stock native-selected native-gen native-authexp;do
    case "$arm" in
      native-stock) flags=stock;;
      native-selected) flags=hash,single,prefix,dry,repair,sparse;;
      native-gen) flags=hash,single,prefix,drygen,repair,sparse;;
      native-authexp) flags=authority;;
    esac
    mkdir -p "$arm"
    # Root tests are a reproducible live dependency, not copied into publication.
    git -C "$repo" archive "$pin" -- '*.go' go.mod | tar -xf - -C "$arm"
    python3 variants.py base.go.txt "$arm/zeros3.go" "$flags"
    cp ma24_native_test.go "$arm/"
    "$(dirname "$go")/gofmt" -w "$arm"/{zeros3.go,ma24_native_test.go}
    (cd "$arm"; "$go" test -c -o "../$arm.test" .) >"logs/$arm.build.log" 2>&1
  done
  exit
fi
if [[ "$phase" == screen ]];then
  export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
  for r in 1 2 3 4 5;do
    if ((r%2));then order='native-stock native-selected native-gen';else order='native-gen native-selected native-stock';fi
    for a in $order; do
      ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA24(NativePlan|NativeChangedKeys|HealthyAnnotation)$' -test.benchmem -test.benchtime=1x -test.timeout=3m >"logs/$a.$r.bench"
    done
  done
  for r in 1 2 3 4 5;do
    if ((r%2));then order='native-stock native-authexp';else order='native-authexp native-stock';fi
    for a in $order;do
      ./"$a.test" -test.v -test.run '^TestMA24AuthorityCounters$' -test.timeout=2m >"logs/$a.$r.authority"
    done
  done
  exit
fi
expr='^Test(FB16ProjectionRandomized|FB16ProjectionWireScale|FB16SignedProjectionReplication|DryRun_(SingleObject_(AllChunksMissing|AllChunksPresent_AlreadyEquivalent|PartialOverlap_ExactAccounting|DestinationConflict|EmptyObject|DuplicateChunkReferences|WeirdKeys)|Recursive_(EmptyPrefix|SeveralObjectsAndCrossObjectReuse|PartialConflicts)|PredictionMatchesActualExecution(_Recursive)?|ReadOnly_FullStoreFingerprintUnchanged)|Repair_HealthyStoreNoFindings|Repair_HealthyChunkNeverRewritten|MA24AuthorityCounters|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$'
# The pinned historical-binary checks load prior engine blobs read-only.
export GIT_DIR="$(git -C "$repo" rev-parse --absolute-git-dir)"
export PATH="$(dirname "$go"):$PATH"
export ZEROS3_BINCACHE="$PWD/historical"
mkdir -p "$ZEROS3_BINCACHE"
if [[ "$phase" == qualify ]];then
 for arm in native-stock native-gen native-authexp;do
  (cd "$arm"; "../$arm.test" -test.v -test.timeout=5m -test.run "$expr") >"logs/$arm.qualified.log" 2>&1
 done
elif [[ "$phase" == race ]];then
 (cd native-gen; "$go" test -race -count=1 -timeout=6m -v -run '^Test(FB16SignedProjectionReplication|FB16ProjectionRandomized|DryRun_Recursive_SeveralObjectsAndCrossObjectReuse|DryRun_ReadOnly_FullStoreFingerprintUnchanged|Repair_HealthyStoreNoFindings|MA24AuthorityCounters|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$' .) >logs/native-gen.race.log 2>&1
else exit 2
fi
