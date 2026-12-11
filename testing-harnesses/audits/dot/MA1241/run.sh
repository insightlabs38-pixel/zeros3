#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df6970/src"
test "$(git hash-object "$base/zeros3.go")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
cp "$base"/{go.mod,*.go} ma1241/src/
test "$(cat ma1236/run.exit)" = 0
patch --batch --fuzz=0 -p1 -d ma1241/src <ma1236/clipped-scan-buffers-df6970.patch >ma1241/raw/zero-fuzz.log
cmp ma1236/src/zeros3.go ma1241/src/zeros3.go
python3 ma1241/generate.py
sha256sum -c lr430/raw/archives.sha256
sha256sum -c lr442/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1241/tmp"
gofmt -w ma1241/src/{zeros3,ma1241_test}.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1241/src/{zeros3,ma1241_test}.go)"
cd ma1241/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1241MixedScanStockAA$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1241MixedScanStockAA ' ../raw/focused.log
printf '0\n' >../run.exit
