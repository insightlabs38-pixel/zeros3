#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
phase=$3
shift 3
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p raw
export GOMAXPROCS=4
if [[ "$phase" == build ]];then
 for label in "$@";do
  tag="native-$label"
  case "$label" in
   stock) flags=stock;;
   all) flags=hint,guardjoin,control,credit,length,snapshot;;
   window) flags=control,credit;;
   slow) flags=control,credit,arena;;
   final) flags="$MA25_FINAL_FLAGS";;
  esac
  mkdir -p "$tag"
  git -C "$repo" archive "$pin" -- '*.go' go.mod | tar -xf - -C "$tag"
  python3 variants.py base.go.txt "$tag/zeros3.go" "$flags"
  python3 oracle.py
  cp ma25_test.go ma25_oracle_test.go ma25_native_test.go "$tag/"
  "$(dirname "$go")/gofmt" -w "$tag"/{zeros3.go,ma25_test.go,ma25_oracle_test.go,ma25_native_test.go}
  (cd "$tag";"$go" test -c -o "../$tag.test" .) >"raw/$tag.build.log" 2>&1
 done
elif [[ "$phase" == bench ]];then
 for r in 1 2 3 4 5;do
  if ((r%2));then order='stock window';else order='window stock';fi
  for a in $order;do
   (cd "native-$a";"../native-$a.test" -test.run '^$' -test.bench '^BenchmarkMA25NativeWindow$' -test.benchmem -test.benchtime=1x -test.timeout=3m) >"raw/native-$a.$r.bench"
  done
 done
elif [[ "$phase" == slow ]];then
 export MA25_SLOW=1
 for r in 1 2 3 4 5;do
  if ((r%2));then order='window slow';else order='slow window';fi
  for a in $order;do
   (cd "native-$a";"../native-$a.test" -test.run '^$' -test.bench '^BenchmarkMA25NativeWindow/(64|256)/false$' -test.benchmem -test.benchtime=1x -test.timeout=3m) >"raw/native-$a.$r.slow"
  done
 done
elif [[ "$phase" == qualify ]];then
 expr='^Test(MA25.*|FB08Native(NamespaceThousandObjects|ControlSignedAndBounded|NegotiationFallsBackToOldPeer|ResumeWaitsForMatchingStream|WireSelection)|FB16ProjectionRandomized|FB16SignedProjectionReplication|FB02_SnapshotDescribeAndRestoreEquivalence|FB02_SnapshotSessionDescribeEqualsFresh|DryRun_PredictionMatchesActualExecution_Recursive|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$'
 for a in "$@";do
  (cd "native-$a";"../native-$a.test" -test.run "$expr" -test.v -test.timeout=5m) >"raw/native-$a.qualified.log" 2>&1
 done
elif [[ "$phase" == race ]];then
 (cd native-final; "$go" test -race -run '^Test(MA25NativeWindows|MA25ExactProjectionJoin|MA25ExactSnapshot|FB08NativeResumeWaitsForMatchingStream|FB16SignedProjectionReplication|FB02_SnapshotDescribeAndRestoreEquivalence)$' -count=1 -timeout=6m -v .) >raw/final-race.log 2>&1
else exit 2
fi
