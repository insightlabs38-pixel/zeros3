#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4486/run.exit || exit 0
test "$(cat ma4478/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2100000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-sst-size.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" MA4486_FIXTURES="$root/ma4478/fixtures"
mkdir -p ma4486/{raw,src,stock}
(cd "$MA4486_FIXTURES";sha256sum *.sst)>ma4486/raw/fixtures.sha256
engine="$root/owner-df117118/upstream/zeros3.go"
cp "$engine" ma4486/stock/zeros3.go
python3 ma4486/generate.py "$engine" "$tmp/unstamped.go"
python3 ma4486/prepare.py ma4478/check.go ma4486/stock/shape_test.go
cp ma4486/{stock,src}/shape_test.go
printf 'package main\nconst want4486=2\n' >ma4486/stock/arm_test.go
printf 'package main\nconst want4486=1\n' >ma4486/src/arm_test.go
cd ma4486/stock;gofmt -w shape_test.go arm_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go arm_test.go);$(cat ../raw/fixtures.sha256)"
run_phase stock ../raw/stock.log go test -count=1 -run TestMA4486 -v zeros3.go shape_test.go arm_test.go
cd ../src;gofmt -w "$tmp/unstamped.go" shape_test.go arm_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go arm_test.go);$(cat ../raw/fixtures.sha256)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run TestMA4486 -v zeros3.go shape_test.go arm_test.go
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$engine" zeros3.go >../candidate-sst-one-length-probe.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$engine" >../reverse-sst-one-length-probe.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$engine" ../candidate-sst-one-length-probe.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-sst-one-length-probe.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$engine"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-sst-one-length-probe.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
