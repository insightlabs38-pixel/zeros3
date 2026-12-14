#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr871/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2400000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr871/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr871/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "lr871/src/$n";done
if [[ -L lr871/src/zeros3.go ]];then unlink lr871/src/zeros3.go;fi
cp ma3121/upstream/zeros3.go lr871/src/zeros3.go
cp lr871/native_test.go lr871/src/audit_snapshot_overlap_test.go
sha256sum -c lr871/archive-inputs.sha256
export LR871_ROOT="$r"
cd lr871/src
gofmt -w audit_snapshot_overlap_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_snapshot_overlap_test.go ../archive-inputs.sha256);$GOMAXPROCS"
run_phase proof ../raw/proof.log go test -short -v -run '^TestLR871ReleaseMetadataOverlap$' -count=1 -timeout=220s
grep 'LR871 family=' ../raw/proof.log >../raw/measurements.txt
test "$(wc -l <../raw/measurements.txt)" = 6
printf '0\n' >../run.exit
