#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
test "$(cat ma1385/run.exit)" = 0
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp" 
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1385/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1385/src/{zeros3,ma1385_cursor_copy_linux_test,ma1385_baseline_test}.go)"
cd ma1385/src
run_phase boundary ../raw/boundary.log go test -short -v -run '^TestMA1385BoundIdentity$' -count=1 -timeout=95s
grep -q '^--- PASS: TestMA1385BoundIdentity ' ../raw/boundary.log
