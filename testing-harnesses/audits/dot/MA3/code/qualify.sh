#!/usr/bin/env bash
set -euo pipefail
root=${1:?absolute worktree directory}
out=${2:?absolute output directory}
mkdir -p "$out"
export GOMAXPROCS=4
cd "$root"
CGO_ENABLED=0 go build -o "$out/engine" zeros3.go
go vet .
echo 'PASS standalone build and go vet'
tests='^(TestDF21LocatorRuns(Differential|StalePack|CrashBeforeRename|Lifecycle|HostilePrefixes)|TestDF21LocatorRunRowFormat|TestLocator_(DifferentialAgainstReferenceMap|TableCases|PublishedLevelsStayBounded)|TestPack_MalformedPacksRejectedSafely)$'
( cd testing-harnesses
  go run ./harness/t1run -mode normal -jobs 1 -root "$root" -run "$tests" -test-timeout 90s -cache "$out/t1" -evidence "$out/normal.json" -summary "$out/normal.tsv"
)
sha256sum "$out/engine"
