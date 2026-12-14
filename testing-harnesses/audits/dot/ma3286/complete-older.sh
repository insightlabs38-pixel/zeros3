#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
if [[ ! -s ma3286/raw/race.log ]]; then
 (
 exec 9>native-stage-0329.lock; flock -w 7200 9
 . ./run-tools/run_phase.sh
 test "$(grep -c 'MA3286 paired round=' ma3286/raw/focus.log)" = 60
 test "$(sha256sum ma3286/raw/focus.log|cut -d' ' -f1)" = "$(awk '{print $2}' ma3286/raw/focus.log.focus.sha256)"
 test -f ma3286/src/zeros3.go
 ! grep -q unique-spread ma3286/src/audit_natural_replay_test.go
 tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
 export TMPDIR="$r/ma3286/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
 cd ma3286/src
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
 run_phase race ../raw/race.log go test -short -race -v -run '^TestMA3286CounterbalancedReplays$' -count=1 -timeout=380s
 test "$(grep -c 'MA3286 paired round=' ../raw/race.log)" = 60
 )
fi
bash ma3286/run-unique.sh
printf '0\n' >ma3286/run.exit
