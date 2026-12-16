#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4422/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4422/src ma4422/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
test "$(cat ma4416/run.exit)" = 0
python3 ma4414/generate.py owner-df117118/upstream/zeros3.go "$tmp/unstamped.go"
cp ma4416/check.go ma4422/src/shape_test.go
sed -i '/next := s.place/a        if label == "quiet" && next != prior { t.Fatal("quiet case missed reuse guard") }' ma4422/src/shape_test.go
cp ma4414/check.go ma4422/src/helpers_test.go
python3 ma4422/generate.py "$tmp/unstamped.go" ma4422/src/stock_test.go
cd ma4422/src;gofmt -w "$tmp/unstamped.go" shape_test.go helpers_test.go stock_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go helpers_test.go stock_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run 'TestMA4416' -v zeros3.go shape_test.go helpers_test.go stock_test.go
 grep -q 'MA4416 policy-change' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-placement-class-quiet-roster.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-placement-class-quiet-roster.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-placement-class-quiet-roster.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-placement-class-quiet-roster.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-placement-class-quiet-roster.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
