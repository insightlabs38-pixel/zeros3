#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ "$(cat ma887/qualify.exit)" = 0 ];then exit 0;fi
if [ -f ma887/raw/recovery.exit ] && [ "$(cat ma887/raw/recovery.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma887/raw/recovery.exit.tmp; mv ma887/raw/recovery.exit.tmp ma887/raw/recovery.exit' EXIT
grep -q '^--- PASS: TestDF45ProducerIdentity' ma887/raw/producer-regenerate.log
test "$(grep -c '^--- FAIL:' ma887/raw/qualify.log)" = 1
test "$(grep -c '^--- PASS:' ma887/raw/qualify.log)" = 10
grep -q '^--- FAIL: TestMA854OnlyShortNativeRangesGetAStreamHint' ma887/raw/qualify.log
grep -q 'git-ofs.pack: no such file' ma887/raw/qualify.log
cmp ma887/reconstruct/zeros3.go ma887/source/zeros3.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma887/tmp"
bash ma887/restore-git-fixture.sh
(cd ma887/source;go test -race -short -v -run '^TestMA854OnlyShortNativeRangesGetAStreamHint$' -count=1 -timeout=110s)>ma887/raw/short-resumed.log 2>&1
(cd ma887/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma887/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma887/zeros3.arm64 zeros3.go)>ma887/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma887/source/zeros3.go ma887/zeros3.{amd64,arm64} >ma887/raw/SHA256SUMS
printf '0\n' >ma887/qualify.exit.tmp
mv ma887/qualify.exit.tmp ma887/qualify.exit
