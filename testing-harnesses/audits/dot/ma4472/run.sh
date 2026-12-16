#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4472/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4472/src ma4472/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
test "$(cat ma4470/run.exit)" = 0
python3 ma4468/materialize.py "$tmp/fixture" >ma4472/raw/materialize.log
export MA4464_FIXTURE="$tmp/fixture"
export MA4472_FILES="$(cd "$MA4464_FIXTURE";sha256sum *.parquet)"
python3 ma4470/generate.py owner-df117118/upstream/zeros3.go "$tmp/unstamped.go"
cp ma4470/check.go ma4472/src/shape_test.go
python3 ma4472/prepare.py "$tmp/unstamped.go" ma4472/src/shape_test.go
cd ma4472/src;gofmt -w "$tmp/unstamped.go" shape_test.go stock_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go stock_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run TestMA4472 -v zeros3.go shape_test.go stock_test.go
 grep -q 'MA4472 case=' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-parquet-authenticated-bloom-gap-split.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-parquet-authenticated-bloom-gap-split.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-parquet-authenticated-bloom-gap-split.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-parquet-authenticated-bloom-gap-split.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-parquet-authenticated-bloom-gap-split.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
