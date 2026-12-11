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
cp "$base"/{go.mod,*.go} ma1393/src/
for x in ma1391;do test "$(cat "$x/run.exit")" = 0;done
python3 ma1393/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1393/tmp"
gofmt -w ma1393/src/ma1393_window_retire_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1393/src/{zeros3,ma1393_window_retire_test}.go)"
cd ma1393/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1393WindowRetire$' -count=1 -timeout=300s
grep -q '^--- PASS: TestMA1393WindowRetire ' ../raw/focused.log
run_phase race ../raw/race.log go test -race -short -v -run "^TestMA1393WindowRetire$" -count=1 -timeout=170s
printf '0\n' >../run.exit
