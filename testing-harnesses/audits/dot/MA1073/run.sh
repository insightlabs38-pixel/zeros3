#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1073/run.exit ] && [ "$(cat ma1073/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1073/run.exit.tmp; mv ma1073/run.exit.tmp ma1073/run.exit' EXIT
for q in ma1067 ma1068;do test "$(cat "$q/run.exit")" = 0;done
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1073/tmp"
cp ma879/pristine/*_test.go ma1073/src/
cp df6566/pristine/{go.mod,*_test.go} ma1073/src/
cp ma1067/src/ma1067_test.go ma1073/src/
python3 ma1073/generate.py
gofmt -w ma1073/src/{zeros3.go,ma1073_test.go,ma1073_tape_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go ma1067/src/zeros3.go ma1073/src/zeros3.go >ma1073/add-on.patch || [ "$?" = 1 ]
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1073/src/zeros3.go >ma1073/combined.patch || [ "$?" = 1 ]
(cd ma1073/src;go test -short -v -run '^Test(MA1073(Tape|PackedWindowReuse)|MA1067Native|AuthorityWindowedDelta|FB12WindowedDryAllocationMatchesPublication)$' -count=1 -timeout=190s)>ma1073/raw/focused.log 2>&1
(cd ma1073/src;go test -race -short -v -run '^Test(MA1073(Tape|PackedWindowReuse)|MA1067Match|AuthorityWindowedDelta)$' -count=1 -timeout=180s)>ma1073/raw/race.log 2>&1
(cd ma1073/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1073/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1073/tmp/zeros3-linux-* >ma1073/raw/binary-pins.txt
