#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4
root=$PWD;native=$(realpath "$1");v="${2:-selected}"
p="$root/variants/$v.json"
(cd "$native";"$g" test -overlay "$p" -count=1 -v -run '^(TestMA32.*|TestP4Deferred(BuildsAfterAcknowledgement|CoalescesIdenticalContent|NeverPublishesForAnotherVersion|SkipsManifestsThatLeftTheNamespace|QueueIsBoundedAndNeverBlocksPuts|ShutdownAbandonsWorkWithoutLeaks|YieldsToForegroundThenRuns|ConcurrentWritersRace)|TestRep(S3TranscriptIdenticalInEveryMode|ConcurrentReadsMixedTiers|SharedChildAcrossFormatsAndRootLifecycle|SharedVirtualComponentAcrossRoots|MerkleRevisionChainSections)|TestC11.*Foreground.*)$' .) > raw/affected.log 2>&1
(cd "$native";"$g" test -overlay "$p" -count=1 -race -v -run '^(TestMA32.*|TestP4Deferred(CoalescesIdenticalContent|ShutdownAbandonsWorkWithoutLeaks|YieldsToForegroundThenRuns|ConcurrentWritersRace)|TestRepConcurrentReadsMixedTiers|TestC11.*Foreground.*)$' .) > raw/race.log 2>&1
"$g" build -o "variants/$v-standalone" "variants/$v.go"
sha256sum zeros3.go "variants/$v.go" "patches/$v.patch" > raw/selected-digests.txt
echo MA32_AFFECTED_RACE_STANDALONE_PASS
