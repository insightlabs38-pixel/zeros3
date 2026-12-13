#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma2802/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2802/crc_rows_test.go ma2768/raw/input-large.sha256 ma2777/raw/input-archive-store.sha256)"
r0="$r/ma2777/tmp/archive-fixture";r1="$r/ma2768/tmp/fixture-large"
(cd "$r0";sha256sum -c "$r/ma2777/raw/input-archive-store.sha256") >ma2802/raw/archive-check.log
(cd "$r1";sha256sum -c "$r/ma2768/raw/input-large.sha256") >ma2802/raw/large-check.log
for shape in archive large;do
 root="$r0";if [[ "$shape" == large ]];then root="$r1";fi
 export MA2802_ROOT="$root" MA2802_SHAPE="$shape"
 (cd ma2802;run_phase "bench-$shape" "raw/bench-$shape.log" go test -v -run '^TestMA2802CopiedRows$' -count=1 -timeout=110s crc_rows_test.go)
done
printf '0\n' >ma2802/run.exit
