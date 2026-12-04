#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4
root=$PWD;native=$(realpath "$1");v="${2:-selected}"
p="$root/variants/qualify-$v.json"
python3 - "$root" "$native" "$v" <<'PY2' > "$p"
import json,sys
r,n,v=sys.argv[1:]
d=json.load(open(r+'/variants/'+v+'.json'))
d['Replace'][n+'/ma32_range_contract_test.go']=r+'/code/range_contract_test.go'
print(json.dumps(d))
PY2
(cd "$native";"$g" test -overlay "$p" -count=1 -v -run '^(TestMA32.*|TestP4Deferred(BuildsAfterAcknowledgement|CoalescesIdenticalContent|NeverPublishesForAnotherVersion|SkipsManifestsThatLeftTheNamespace|QueueIsBoundedAndNeverBlocksPuts|ShutdownAbandonsWorkWithoutLeaks|YieldsToForegroundThenRuns|ConcurrentWritersRace)|TestRep(S3TranscriptIdenticalInEveryMode|ConcurrentReadsMixedTiers|SharedChildAcrossFormatsAndRootLifecycle|SharedVirtualComponentAcrossRoots|MerkleRevisionChainSections)|TestB8(CanonicalCrossFormat|ZipExact)|TestC11BackgroundYield)$' .) > raw/affected.log 2>&1
(cd "$native";"$g" test -overlay "$p" -count=1 -race -v -run '^(TestMA32.*|TestP4Deferred(CoalescesIdenticalContent|ShutdownAbandonsWorkWithoutLeaks|YieldsToForegroundThenRuns|ConcurrentWritersRace)|TestRepConcurrentReadsMixedTiers|TestC11BackgroundYield)$' .) > raw/race.log 2>&1
"$g" build -o "variants/$v-standalone" "variants/$v.go"
sha256sum zeros3.go "variants/$v.go" "patches/$v.patch" > raw/selected-digests.txt
echo MA32_AFFECTED_RACE_STANDALONE_PASS
