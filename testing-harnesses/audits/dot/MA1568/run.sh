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
cp "$base"/{go.mod,*.go} ma1568/src/
python3 ma1568/generate.py
python3 ma1568/capture.py >ma1568/raw/inputs.log
python3 ma1568/generate.py
python3 ma1568/capture.py >ma1568/raw/inputs.log
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1568/tmp"
cp ma1568/ma1568_test.go ma1568/src/
gofmt -w ma1568/src/ma1568_test.go
export MA1568_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1568/src/{zeros3,ma1566_generated,ma1567_generated,ma1568_test,ma1568_generated}.go ma1568/tmp/{git-code,git-docs,ffmpeg-code,ffmpeg-docs})"
cd ma1568/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1568ExactDecoderHoldouts$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA1568ExactDecoderHoldouts' ../raw/focused.log
test "$(grep -c 'MA1568 exact' ../raw/focused.log)" = 28
run_phase paired ../raw/paired.log go test -run '^$' -bench '^BenchmarkMA1568DecoderHoldouts$' -benchtime=60ms -count=1 -timeout=120s
test "$(grep -c '^BenchmarkMA1568DecoderHoldouts/' ../raw/paired.log)" = 84
printf '0\n' >../run.exit
