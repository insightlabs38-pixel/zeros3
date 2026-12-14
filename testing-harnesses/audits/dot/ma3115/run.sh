#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3115/run.exit || exit 0
test "$(cat ma3109/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3115/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for arm in stock candidate;do
 dst="$r/ma3115/src-$arm"
 for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" "$dst";done
 test ! -L "$dst/zeros3.go"
 cp "$r/ma3115/applied_test.go" "$dst/audit_applied_test.go"
 if [[ "$arm" == stock ]];then
   cp ma3044/upstream/zeros3.go "$dst/zeros3.go"
   test "$(git hash-object "$dst/zeros3.go")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
 else
   cp ma3109/src/zeros3.go "$dst/zeros3.go"
   test "$(git hash-object "$dst/zeros3.go")" = "$(cat ma3109/raw/engine.blob)"
 fi
 ( cd "$dst"
   export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_applied_test.go);$GOMAXPROCS"
   run_phase "build-$arm" "../raw/build-$arm.log" go test -c -o "../tmp/test-$arm"
   test -x "../tmp/test-$arm"
 )
done
cd ma3115
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/test-stock tmp/test-candidate run.sh summarize.py);$GOMAXPROCS"
audit_matrix() {
 for pair in 'A B C' 'C B A' 'B A C' 'C A B' 'A C B';do
   for which in $pair;do
     printf 'MA3115_ROUND pair=%s arm=%s\n' "$pair" "$which"
     binary=stock
     if [[ "$which" == B ]];then binary=candidate;fi
     "tmp/test-$binary" -test.v -test.short -test.run '^TestMA3115Applied$' -test.timeout=700s || return $?
   done
 done
}
run_phase replay raw/replay.log audit_matrix
test "$(grep -c 'MA3115 exact signed batches=9 archived=18' raw/replay.log)" = 30
test "$(grep -c MA3115_BATCH raw/replay.log)" = 270
python3 summarize.py raw/replay.log >raw/paired.json
printf '0\n' >run.exit
