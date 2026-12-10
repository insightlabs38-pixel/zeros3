#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma852/run.exit ] && [ "$(cat ma852/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma852/run.exit.tmp;mv ma852/run.exit.tmp ma852/run.exit' EXIT
test "$(cat ma851/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma852/tmp"
python ma852/instrument.py
gofmt -w ma852/src/{zeros3.go,ma852_test.go}
(cd ma852/src;go test -short -run '^TestMA852SignedSizeHintAblation$' -count=1 -v -timeout=175s)>ma852/raw/signed.log 2>&1
