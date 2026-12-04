#!/usr/bin/env bash
set -euo pipefail
work=${1:?candidate source checkout with all three test files}
out=${2:?absolute scratch evidence directory}
mkdir -p "$out"
cd "$work"
export GOMAXPROCS=4
tests='^(TestMA2ScanDifferential|TestP1A_(VerifyPackExact.*|PackPublishFailure.*|StagedPackCorruption.*)|TestPack_(MalformedPacks.*|PayloadAndRecordHeader.*|DuplicateCopies.*|ParityRestores.*|CompactCrashPoints)|TestPackCompression_(InvalidRecordLengths.*|RecordIndexCodec.*|DeepVerifyDetects.*)|TestLocator_(Differential.*|TableCases)|TestDirectPack_(BuilderEmits.*|RecordOrder.*))$'
go version
CGO_ENABLED=0 go build -o "$out/ma2-engine" zeros3.go
go vet .
echo 'PASS standalone build and go vet'
( cd testing-harnesses
  go run ./harness/t1run -mode normal -jobs 1 -root "$work" -run "$tests" -test-timeout 90s -cache "$out/t1" -evidence "$out/normal.json" -summary "$out/normal.tsv"
)
go test -run '^$' -fuzz '^FuzzMA2ScanDifferential$' -parallel 2 -fuzztime 15s -fuzzminimizetime 1x .
sha256sum "$out/ma2-engine"
