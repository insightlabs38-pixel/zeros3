#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3202/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3200/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2450000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3202/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2500MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3202/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3202/src/$n";done
test ! -L ma3202/src/zeros3.go
cp ma3200/src/zeros3.go ma3202/src/zeros3.go
python3 ma3202/build-test.py ma3191/native_test.go ma3197/payload.in ma3202/src/audit_group_publication_test.go
sha256sum -c lr871/archive-inputs.sha256
export MA3197_ROOT="$r"
cd ma3202/src
gofmt -w audit_group_publication_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_group_publication_test.go ../../lr871/archive-inputs.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3202OfflinePackedPublication$' -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3202OfflinePackedPublication$' -count=1 -timeout=280s
for lane in focus race;do grep -q 'MA3202 exact cut/reopen/regeneration scopes=3' "../raw/$lane.log";done
printf '0\n' >../run.exit
