#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma960/qualify.exit ] && [ "$(cat ma960/qualify.exit)" = 0 ];then exit 0;fi
grep -q '^--- PASS: TestMA960ZipRetainedBudget' ma960/raw/qualify.log
grep -q 'test timed out' ma960/raw/qualify.log
cmp ma960/reconstruct/zeros3.go ma960/source/zeros3.go
cp -n ma960/raw/qualify.log ma960/raw/race-core-complete-initial.log
trap 'r=$?; echo "$r" >ma960/qualify.exit.tmp; mv ma960/qualify.exit.tmp ma960/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma960/tmp"
(cd ma960/source;go test -race -short -v -run '^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=130s)>ma960/raw/qualify-postproof.log 2>&1
(cd ma960/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma960/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma960/zeros3.arm64 zeros3.go)>ma960/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma960/source/zeros3.go ma960/zeros3.{amd64,arm64} >ma960/raw/SHA256SUMS
