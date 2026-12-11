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
cp "$base"/{go.mod,*.go} ma1567/src/
python3 ma1567/generate.py
python3 ma1567/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1567/tmp"
cp ma1567/ma1567_test.go ma1567/src/
gofmt -w ma1567/src/ma1567_test.go
export MA1567_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1567/src/{zeros3,ma1567_test,ma1567_generated}.go lr430/inputs/{nginx-1.28.0,curl-8.14.1}.tar.gz)"
cd ma1567/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1567ExactOverlapCopy$' -count=1 -timeout=120s
grep -q '^--- PASS: TestMA1567ExactOverlapCopy' ../raw/focused.log
test "$(grep -c 'MA1567 exact' ../raw/focused.log)" = 36
run_phase paired ../raw/paired.log go test -run '^$' -bench '^BenchmarkMA1567OverlapCopy$' -benchtime=60ms -count=1 -timeout=120s
test "$(grep -c '^BenchmarkMA1567OverlapCopy/' ../raw/paired.log)" = 108
printf '0\n' >../run.exit
