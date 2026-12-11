#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
a="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} lr496/src/
python3 lr496/generate.py
export LR496_INPUT="$PWD/lr464/corpus"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr496/tmp"
gofmt -w lr496/src/{lr496_heat_transfer_test,lr496_corpus_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr496/src/{zeros3,lr496_heat_transfer_test,lr496_corpus_test}.go)"
cd lr496/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR496HeatTransfer$' -count=1 -timeout=300s
test "$(grep -c 'LR496 mixed=' ../raw/focused.log)" = 144
printf '0\n' >../run.exit
