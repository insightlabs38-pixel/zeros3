#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4484/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2100000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-memo-eligibility.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" MA4484_FIXTURES="$tmp/fixture"
mkdir -p ma4484/{probe,src,raw} "$MA4484_FIXTURES"
cp ma4482/base/wide-dispersed.parquet ma4110/data/pa_{brotli,lz4_raw}.parquet "$MA4484_FIXTURES"
(cd "$MA4484_FIXTURES";sha256sum *.parquet) >ma4484/raw/fixtures.sha256
pristine="$root/owner-df117118/upstream/zeros3.go"
python3 ma4484/generate.py "$pristine" ma4484/probe/zeros3.go probe
python3 ma4484/generate.py "$pristine" "$tmp/unstamped.go" clean
cp ma4484/check.go ma4484/probe/shape_test.go
cp ma4484/check.go ma4484/src/shape_test.go
cp ma4484/probe.go ma4484/probe/arm_test.go
cp ma4484/clean.go ma4484/src/arm_test.go
cd ma4484/probe
gofmt -w zeros3.go shape_test.go arm_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go arm_test.go);$(cat ../raw/fixtures.sha256)"
run_phase probe ../raw/probe.log go test -count=1 -run '^TestMA4484' -v zeros3.go shape_test.go arm_test.go
cd ../src
gofmt -w "$tmp/unstamped.go" shape_test.go arm_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go arm_test.go);$(cat ../raw/fixtures.sha256)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestMA4484' -v zeros3.go shape_test.go arm_test.go
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$pristine" zeros3.go >../candidate-parquet-hard-only-memo.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$pristine" >../reverse-parquet-hard-only-memo.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$pristine" ../candidate-parquet-hard-only-memo.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-parquet-hard-only-memo.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$pristine"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-parquet-hard-only-memo.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
