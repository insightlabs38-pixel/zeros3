#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} ma1377/src/
cp ma1375/src/zeros3.go ma1377/src/zeros3.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1377/tmp"
gofmt -w ma1377/src/ma1377_pack_scratch_linux_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1377/src/{zeros3,ma1377_pack_scratch_linux_test}.go)"
cd ma1377/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1377DeflateV1V2$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1377DeflateV1V2 ' ../raw/focused.log
run_phase race ../raw/race.log go test -race -short -v -run "^TestMA1377DeflateV1V2$" -count=1 -timeout=160s
printf '0\n' >../run.exit
