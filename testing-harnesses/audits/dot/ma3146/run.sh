#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3146/run.exit || exit 0
test "$(cat ma3136/run.exit)" = 0
test "$(cat ma3121/run.exit)" = 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3146/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3146/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3146/src/$n"
done
export MA3146_FIXTURES="$r"
printf "%s  %s\n" 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9 lr752/tmp/cmake-4.2.3.tar.gz | sha256sum -c
(cd lr735/fixture; sha256sum -c ../raw/archives.sha256)
python3 ma3146/controls.py ma3146/src
cp ma3120/history_pages_test.go ma3146/src/audit_fixture_pages_test.go
test ! -L ma3146/src/zeros3.go
python3 ma3146/clean.py "$owner" ma3146/tmp/unstamped.go
gofmt -w ma3146/tmp/unstamped.go ma3146/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3146/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3146/raw/engine.blob ]] || [[ "$(git hash-object ma3146/src/zeros3.go)" != "$(cat ma3146/raw/engine.blob)" ]];then
 cp ma3146/tmp/unstamped.go ma3146/src/zeros3.go
 rm -f ma3146/raw/stamp.log.stamp.sha256
 (cd ma3146/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3146/src/zeros3.go >ma3146/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3146/src/zeros3.go || [[ $? == 1 ]]) >ma3146/sealed-df9596-release-warm-plan-scratch.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3146/sealed-df9596-release-warm-plan-scratch.patch >ma3146/raw/reapply.log
cmp "$tmp/zeros3.go" ma3146/src/zeros3.go
cd ma3146/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go ../../lr735/raw/archives.sha256);$GOMAXPROCS"
targets='^(TestMA3146ReleaseWarmLifetime|TestDF45ProducerIdentity|TestDF53PredictedTrialsExact|TestDF96OptimizeLeavesServingCache)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
for p in focus race;do
 grep -q 'MA3146 exact held-out graph comparisons=8' "../raw/$p.log"
 grep -q '^--- PASS: TestDF53PredictedTrialsExact' "../raw/$p.log"
done
grep -h -E 'MA3146 exact|^--- PASS: Test(DF53PredictedTrialsExact|DF96OptimizeLeavesServingCache)' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
