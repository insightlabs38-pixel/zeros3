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
cp "$base"/{go.mod,*.go} ma1521/src/
export MA1484_WORKSPACE="$PWD"
export MA1484_RAW="$PWD/ma1521/raw"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1521/tmp"
cp ma1521/ma1521_test.go ma1521/src/
gofmt -w ma1521/src/ma1521_test.go
cp ma1519/ma1519_test.go ma1521/src/
export MA1519_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1521/src/{zeros3,ma1519_test,ma1521_test}.go ma1510/corpus/ffmpeg-7.1.6.tar.xz)"
cd ma1521/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1521ExactEntropyTerms$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA1521ExactEntropyTerms' ../raw/focused.log
run_phase paired ../raw/paired.log go test -run '^$' -bench '^BenchmarkMA1521FullBlockEntropy$' -benchtime=60ms -count=3 -timeout=180s
test "$(grep -c '^BenchmarkMA1521FullBlockEntropy/' ../raw/paired.log)" = 54
printf '0\n' >../run.exit
