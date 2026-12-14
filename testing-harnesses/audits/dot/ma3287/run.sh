#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3287/run.exit || exit 0
. ./run-tools/run_phase.sh
for s in ma3278 lr891 ma3285; do test "$(cat "$s/run.exit")" = 0; done
test "$(git hash-object ma3285/src/zeros3.go)" = "$(cat ma3285/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3287/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3287/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3287/src/$n";done
test ! -L ma3287/src/zeros3.go
cp ma3285/src/audit_reach_inputs_test.go ma3287/src/
python3 ma3287/instrument.py ma3285/src/zeros3.go ma3287/src/zeros3.go
cp ma3287/ma3287_test.go ma3287/src/audit_writer_mu_test.go
cd ma3287/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3287SignedWriterContention$' -count=4 -timeout=300s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3287SignedWriterContention$' -count=2 -timeout=320s
test "$(grep -c 'MA3287 exact density=' ../raw/focus.log)" = 32
test "$(grep -c 'MA3287 exact density=' ../raw/race.log)" = 16
printf '0\n' >../run.exit
