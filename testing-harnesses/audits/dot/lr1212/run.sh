#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 7>resume-df123124-queue.lock; flock -w 5100 7
exec 8>resume-df103-current.lock; flock -w 5100 8
exec 9>native-stage-0329.lock; flock -w 5100 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f lr1212/run.exit || exit 0
t="$(mktemp -d /tmp/zs-native-cut-reuse-cursor.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
mkdir -p lr1212/raw
. ./run-tools/run_phase.sh
python3 lr1210/extract.py "$base" "$t/clean.go"
cp lr1212/check.go "$t/clean_test.go"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOTOOLCHAIN=local GO111MODULE=off GOFLAGS="-p=1" GOMAXPROCS=2
(cd "$t"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum clean.go clean_test.go)"
 run_phase clean "$root/lr1212/raw/clean.log" go test -v -count=5 -bench . -benchtime=80ms clean.go clean_test.go
)
printf '0\n' >lr1212/run.exit
