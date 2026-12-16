#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4480/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4480/{src,raw}
tmp="$(mktemp -d /tmp/zs-bloom-dispatch.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
python3 ma4470/generate.py owner-df117118/upstream/zeros3.go "$tmp/unstamped.go"
cp ma4470/check.go ma4480/src/shape_test.go
python3 ma4472/prepare.py "$tmp/unstamped.go" ma4480/src/shape_test.go
gofmt -w "$tmp/unstamped.go"
python3 ma4480/index_gaps.py "$tmp/unstamped.go"
cp ma4480/index_test.go ma4480/src/index_test.go
python3 ma4468/materialize.py "$tmp/fixture" >ma4480/raw/materialize.log
export MA4464_FIXTURE="$tmp/fixture"
cd ma4480/src
gofmt -w "$tmp/unstamped.go" index_test.go shape_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go index_test.go);$(cd "$MA4464_FIXTURE";sha256sum *.parquet)"
run_phase focus ../raw/focus.log go test -count=1 -run 'TestMA(4480|4472)' -v zeros3.go shape_test.go index_test.go
run_phase race ../raw/race.log go test -race -count=1 -run 'TestMA4480GapDispatchParity|TestMA4472' -v zeros3.go shape_test.go index_test.go
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-parquet-indexed-bloom-gap.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-parquet-indexed-bloom-gap.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-parquet-indexed-bloom-gap.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-parquet-indexed-bloom-gap.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-parquet-indexed-bloom-gap.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
