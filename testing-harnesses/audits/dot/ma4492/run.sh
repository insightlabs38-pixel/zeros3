#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4492/run.exit || exit 0
for m in ma4480 ma4482 ma4484;do test "$(cat "$m/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2100000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-parquet-focused-portfolio.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" MA4464_FIXTURE="$root/ma4482/fixtures" MA4484_FIXTURES="$tmp/fixture"
mkdir -p ma4492/{src,raw} "$MA4484_FIXTURES"
cp ma4482/base/wide-dispersed.parquet ma4110/data/pa_{brotli,lz4_raw}.parquet "$MA4484_FIXTURES"
(cd "$MA4484_FIXTURES";sha256sum *.parquet) |cmp - ma4484/raw/fixtures.sha256
test "$(sha256sum "$MA4464_FIXTURE/multigap.parquet"|cut -d' ' -f1)" = 8f33773127b5b237250ab8262eea15214769c9f62274d91fd0fe36666460c7f6
python3 ma4470/generate.py "$base" "$tmp/unstamped.go"
cp ma4470/check.go "$tmp/just-build-test.go"
python3 ma4472/prepare.py "$tmp/unstamped.go" "$tmp/just-build-test.go"
gofmt -w "$tmp/unstamped.go"
python3 ma4480/index_gaps.py "$tmp/unstamped.go"
python3 ma4484/generate.py "$tmp/unstamped.go" "$tmp/combined.go" clean
cp ma4484/check.go ma4492/src/memo_test.go
cp ma4484/clean.go ma4492/src/arm_test.go
python3 ma4482/prepare.py ma4470/check.go ma4492/src/multigap_test.go
cd ma4492/src;gofmt -w "$tmp/combined.go" *.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/combined.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ./*_test.go "$MA4464_FIXTURE/multigap.parquet" "../../ma4484/raw/fixtures.sha256")"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run 'TestMA(4482|4484)' -v zeros3.go *_test.go
 grep -q 'recipe_sha=70fa6293d468119d5b05bf1417ed449dadd61bd0f5f796029d57890ac228f8e3' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-parquet-indexed-bloom-memo.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-parquet-indexed-bloom-memo.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$base" ../candidate-parquet-indexed-bloom-memo.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-parquet-indexed-bloom-memo.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-parquet-indexed-bloom-memo.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
