#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3082/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3082/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3082/src/;done
test ! -L ma3082/src/zeros3.go
test "$(git hash-object ma3044/upstream/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
sha256sum -c lr847/archive.sha256
test ! -L ma3082/src/zeros3.go || unlink ma3082/src/zeros3.go
test "$(cat ma3080/run.exit)" = 0
python3 ma3080/generate.py ma3044/upstream/zeros3.go ma3082/src/zeros3.go ma3082/tmp/not-used.go
cp ma3082/shards_test.go ma3082/src/audit_shards_test.go
gofmt -w ma3082/src/{zeros3,audit_shards_test}.go
cd ma3082/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_shards_test.go);$GOMAXPROCS"
run_phase timing ../raw/timing.log env MA3082_TIMING=1 go test -short -v -run '^TestMA3082Reads$' -timeout=850s -count=1
grep -q 'MA3082 exact signed span reads=78000' ../raw/timing.log
test "$(grep -c MA3082_PAIR ../raw/timing.log)" = 200
printf '0\n' >../run.exit
