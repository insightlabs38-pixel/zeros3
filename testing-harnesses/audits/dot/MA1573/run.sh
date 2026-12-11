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
cp "$base"/{go.mod,*.go} ma1573/src/
python3 ma1573/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1573/tmp"
cp ma1573/ma1573_test.go ma1573/src/
gofmt -w ma1573/src/ma1573_test.go
export MA1573_WORKSPACE="$PWD"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1573/src/{zeros3,ma1573_test,ma1573_generated}.go lr430/inputs/nginx-1.28.0.tar.gz lr430/inputs/curl-8.14.1.tar.gz lr442/inputs/{jq-1.8.1,libpng-1.6.51}.tar.gz)"
cd ma1573/src
run_phase focused ../raw/focused.log go test -v -run '^TestMA1573WidthAwareColdPricing$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1573WidthAwareColdPricing' ../raw/focused.log
test "$(grep -c 'MA1573 exact' ../raw/focused.log)" = 36
printf '0\n' >../run.exit
