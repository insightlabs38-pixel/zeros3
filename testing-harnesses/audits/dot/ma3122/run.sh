#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3122/run.exit || exit 0
test "$(cat ma3116/run.exit)" = 0
test "$(cat ma3121/run.exit)" = 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3122/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3122/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3122/src/$n"
done
cp ma3116/point_test.go ma3122/src/audit_point_test.go
test ! -L ma3122/src/zeros3.go
python3 ma3116/clean.py "$owner" ma3122/tmp/unstamped.go
gofmt -w ma3122/tmp/unstamped.go ma3122/src/audit_point_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3122/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3122/raw/engine.blob ]] || [[ "$(git hash-object ma3122/src/zeros3.go)" != "$(cat ma3122/raw/engine.blob)" ]];then
 cp ma3122/tmp/unstamped.go ma3122/src/zeros3.go
 rm -f ma3122/raw/stamp.log.stamp.sha256
 (cd ma3122/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3122/src/zeros3.go >ma3122/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3122/src/zeros3.go || [[ $? == 1 ]]) >ma3122/sealed-df9596-persisted-point-history-projection.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3122/sealed-df9596-persisted-point-history-projection.patch >ma3122/raw/reapply.log
cmp "$tmp/zeros3.go" ma3122/src/zeros3.go
cd ma3122/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_point_test.go);$GOMAXPROCS"
targets='^(TestMA3116.*|TestRestore_.*|TestVersions_FullLifecycleAcrossRestart|TestCLI_VersionsRestoreGCDoctor_Smoke|TestLayoutMatrix_HistoryRestoreAndDeleteSurviveMaintenance|TestDF45ProducerIdentity|TestDF95FirstSearch|TestDF96BackgroundLoadsProbeOnly|TestDF96PlanCachePooledWriter)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=1000s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1200s
for p in focus race;do
 grep -q 'MA3116 exact encoding and validation controls=7' "../raw/$p.log"
 grep -q 'MA3116 exact persisted version lookups=240 and restored bodies=3' "../raw/$p.log"
 grep -q 'MA3116 exact signed historical descriptors=5 missing=1' "../raw/$p.log"
done
grep -h -E 'MA3116 exact|^--- PASS: Test(Restore_ZeroCopy|Versions_FullLifecycleAcrossRestart|DF95FirstSearch|DF96BackgroundLoadsProbeOnly|DF96PlanCachePooledWriter)' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
