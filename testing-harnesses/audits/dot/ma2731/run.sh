#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2731/run.exit || exit 0
for i in ma2705 ma2713 ma2718 ma2727 lr803;do test "$(cat "$i/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2731/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$r/ma2705/src"; old="$base/zeros3.go"
test "$(git hash-object "$old")" = c0384497b24ef7e1b7c8ce029e976dab1ad9135a
cp "$old" ma2731/stage/full-temp.go
patch --batch --forward --fuzz=0 ma2731/stage/full-temp.go <ma2713/bounded-unique-verification-read-results.patch >ma2731/raw/apply.log
python3 ma2727/parallel_only.py ma2731/stage/full-temp.go ma2731/stage/prestamp.go
gofmt -w ma2731/stage/prestamp.go
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2731/src/;done
gofmt -w ma2731/ring_only_test.go
cp ma2718/paired_verify_cli_test.go ma2713/{read_ring_test.go,stock_run_test.go} ma2731/ring_only_test.go ma2731/src/
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$old" ma2731/stage/prestamp.go);$GOMAXPROCS"
cp ma2731/stage/prestamp.go ma2731/src/zeros3.go
(cd ma2731/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=200s)
git hash-object ma2731/src/zeros3.go >ma2731/raw/engine.blob
(diff -u --label a/zeros3.go --label b/zeros3.go "$old" ma2731/src/zeros3.go || [[ $? == 1 ]]) >ma2731/parallel-ring-only.patch
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2731/src/zeros3.go);$GOMAXPROCS"
run_phase cli ma2731/raw/cli.log env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ma2731/tmp/build-amd64 ma2731/src/zeros3.go
export MA2731_STOCK="$r/ma2705/tmp/build-amd64" MA2731_RING="$r/ma2731/tmp/build-amd64"
export MA2718_CMAKE="$r/lr735/fixture/cmake-4.3.5.tar.gz" MA2731_LIBARCHIVE="$r/lr803/fixture/libarchive-3.8.9.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2731/src/{zeros3.go,ring_only_test.go,paired_verify_cli_test.go,read_ring_test.go,stock_run_test.go} "$MA2731_STOCK" "$MA2731_RING" "$MA2718_CMAKE" "$MA2731_LIBARCHIVE");$GOMAXPROCS"
cd ma2731/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2731ParallelRingOnlyCLI|TestMA2713UniqueReadRingExact|TestDF88WholeWindowsEqualOnePlan|TestDF88WholeDamageBetweenReads|TestDF45ProducerIdentity)$' -count=1 -timeout=270s
run_phase race ../raw/race.log go test -short -race -v -run '^(TestMA2713UniqueReadRingExact|TestDF88WholeDamageBetweenReads|TestDF45ProducerIdentity)$' -count=1 -timeout=240s
printf '0\n' >../run.exit
