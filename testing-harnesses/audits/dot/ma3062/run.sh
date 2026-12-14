#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3062/run.exit || exit 0
test -s ma3055/raw/race.log
test "$(grep -c '^--- PASS: TestMA3045Fixed ' ma3055/raw/race.log)" = 12
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3062/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=2 -buildvcs=false" GOPROXY=off GOSUMDB=off
bash ma3044/upstream-overlay.sh
python3 ma3062/prepare-fixtures.py restore-690e/base.tar.gz ma3062/fixture-inputs.git-blobs ma3062/src --strict >ma3062/raw/fixture-preflight.txt
mkdir -p ma3062/tmp/home ma3062/tmp/fast-cache
while read -r h p;do test "$(git hash-object "ma3062/upstream/$p")" = "$h";done <ma3062/runner-inputs.git-blobs
for f in "$r"/ma2729/src/{go.mod,zeros3*_test.go};do
 case "${f##*/}" in zeros3_df92_test.go) continue;; esac
 ln -sfn "$f" "ma3062/src/${f##*/}"
done
for stage in ma2884 ma2967 ma3044;do
 while read -r h f;do
  case "$f" in zeros3.go|zeros3_df92_test.go) continue;; esac
  ln -sfn "$r/$stage/upstream/$f" "ma3062/src/$f"
 done <"$stage/upstream-root.git-blobs"
done
test ! -L ma3062/src/zeros3.go && test ! -L ma3062/src/zeros3_df92_test.go
cp ma3044/upstream/zeros3.go ma3062/src/zeros3.go
cp ma2967/upstream/zeros3_df92_test.go ma3062/src/zeros3_df92_test.go
python3 ma3062/check-root.py ma3062/src ma3062/root.df94.git-blobs >ma3062/raw/source-proof.txt
patch --fuzz=0 --batch ma3062/src/zeros3_df92_test.go <ma3055/bounded-concurrent-inventory-test.patch >>ma3062/raw/source-proof.txt
test "$(git hash-object ma3062/src/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
printf 'unchanged production blob: %s\n' 5b26f4bbe9120694084db55cb7cb761681b8af66 >>ma3062/raw/source-proof.txt
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3062/{root.df94,runner-inputs,fixture-inputs}.git-blobs ma3062/src/zeros3_df92_test.go)"
run_phase harness ma3062/raw/build-runner.log go build -o ma3062/tmp/t1run ma3062/upstream/testing-harnesses/harness/t1run/*.go
# The runner still uses exact identity caching, so an interrupted identical
# attempt can reuse completed results. The isolated cache starts empty.
rc=0
timeout --kill-after=15s 700s env -i PATH="$PATH" HOME="$r/ma3062/tmp/home" TMPDIR="$TMPDIR" GOTMPDIR="$GOTMPDIR" GOCACHE="$GOCACHE" GOTOOLCHAIN=local GOFLAGS="$GOFLAGS" GOPROXY=off GOSUMDB=off GOMAXPROCS=2 \
 "$r/ma3062/tmp/t1run" -root "$r/ma3062/src" -mode normal -fast 1 -jobs 4 -mem-mib 4800 -disk-mib 870 -test-timeout 75s -cache "$r/ma3062/tmp/fast-cache" -costs "$r/ma3062/upstream/testing-harnesses/z4/t1/costs-normal.json" -evidence "$r/ma3062/tmp/evidence.json" -summary "$r/ma3062/tmp/per-test.tsv" >ma3062/tmp/runner.log 2>&1 || rc=$?
printf '%s\n' "$rc" >ma3062/raw/process.exit
python3 ma3062/summarize.py ma3062/tmp/evidence.json ma3062/raw/process.exit >ma3062/raw/fast-summary.json
printf '0\n' >ma3062/run.exit
