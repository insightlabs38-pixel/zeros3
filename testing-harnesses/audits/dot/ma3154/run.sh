#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test ! -f ma3154/run.exit || exit 0
for dep in ma3119 ma3121 ma3142;do
 [[ "$(cat "$dep/run.exit" 2>/dev/null)" == 0 ]] || { echo "Waiting for $dep"; exit 75; }
done
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3154/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3154/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 MA3154_FIXTURES="$r/lr737/fixture"
owner="$r/ma3121/upstream/zeros3.go"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
(cd lr737/fixture;sha256sum -c ../raw/archives.sha256)
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3154/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3154/src/$n"
done
cp ma3120/history_pages_test.go ma3154/src/audit_archive_pages_test.go
cp ma3154/native_test.go ma3154/src/audit_prune_protected_test.go
cp ma3142/readback_test.go ma3154/src/audit_release_readback_test.go
test ! -L ma3154/src/zeros3.go
python3 ma3154/generate.py "$owner" ma3154/src/zeros3.go ma3154/src/audit_prune_stock_test.go
gofmt -w ma3154/src/zeros3.go ma3154/src/audit_prune_stock_test.go
git hash-object ma3154/src/zeros3.go >ma3154/raw/experiment.blob
cd ma3154/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_{prune_protected,prune_stock,archive_pages,release_readback}_test.go);$GOMAXPROCS"
targets='^(TestMA3154.*|TestDF48.*|TestVersions_FullLifecycleAcrossRestart)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
for p in focus race;do
 grep -q 'MA3154 exact release plans=324' "../raw/$p.log"
 grep -q 'MA3154 protected decoder controls=3' "../raw/$p.log"
 grep -q '^--- PASS: TestVersions_FullLifecycleAcrossRestart' "../raw/$p.log"
done
grep -h 'MA3154_LANE' ../raw/{focus,race}.log >../raw/byte-proof.txt
printf '0\n' >../run.exit
