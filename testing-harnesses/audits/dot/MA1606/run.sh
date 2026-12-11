#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 2400 9
test "$(cat ma1605/run.exit)" = 0
av="$(df -B1 . | awk 'NR==2{print $4}')";if [ "$av" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1606/tmp"
cp ma1605/src/{go.mod,*.go} ma1606/src/
cp ma1606/ma1606_test.go ma1606/src/
gofmt -w ma1606/src/ma1606_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export MA1606_WORKSPACE="$PWD" AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1606/src/zeros3.go ma1606/src/ma1606_test.go lr430/inputs/curl-8.14.1.tar.gz)"
cd ma1606/src
for mode in focused race;do
 flags=()
 if [ "$mode" = race ];then flags+=(-race);fi
 run_phase "$mode" "../raw/$mode.log" go test "${flags[@]}" -short -v -run '^TestMA1606WorkspaceSourceModes$' -count=1 -timeout=180s
 test "$(grep -c 'MA1606 exact' "../raw/$mode.log")" = 3
done
printf '0\n' >../run.exit
