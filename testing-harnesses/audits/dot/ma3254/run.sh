#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3254/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3251/run.exit)" = 0
test "$(git hash-object ma3251/src/zeros3.go)" = 48dce868f27ac2b8c743620b0fcb17fa591d4fea
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2100000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3254/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3254/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3254/src/$n";done
test ! -L ma3254/src/zeros3.go
cp "$r/ma3251/src/zeros3.go" ma3254/src/zeros3.go
cp ma3231/src/audit_signed_expiry_contention_test.go ma3254/src/
cd ma3254/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^TestMA3231CancelAtSync$' -count=1 -timeout=270s
run_phase race ../raw/race.log go test -race -v -run '^TestMA3231CancelAtSync$' -count=1 -timeout=320s
for p in focus race;do test "$(grep -c 'MA3231 exact cancel after initial append' "../raw/$p.log")" = 2;done
printf '0\n' >../run.exit
