#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4452/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4452/src ma4452/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
for k in ma4422 ma4430 ma4432 ma4436 ma4440 ma4446;do test "$(cat "$k/run.exit")" = 0;done
python3 ma4428/generate.py owner-df117118/upstream/zeros3.go "$tmp/place-base.go"
python3 ma4432/generate.py "$tmp/place-base.go" "$tmp/unstamped.go"
cp ma4436/src/{shape_test.go,stock_test.go,dirty_test.go,full_control_test.go} ma4452/src/
# Rebuild baseline comparator from original clean stock to avoid replacing a
# previously wrapped reference twice.
cp ma4430/src/stock_test.go ma4452/src/stock_test.go
python3 ma4436/compose.py "$tmp/unstamped.go" owner-df117118/upstream/zeros3.go ma4422/src/zeros3.go ma4452/src/stock_test.go ma4452/src/full_control_test.go
python3 ma4452/merge.py "$tmp/unstamped.go" ma4446/src/zeros3.go ma4440/src/zeros3.go
cp ma4446/src/shape_test.go ma4452/src/append_test.go
cp ma4446/src/stock_test.go ma4452/src/append_control_test.go
sed -e 's/ok4434/ok4452/g' -e 's/owner4434/owner4452/g' ma4440/src/shape_test.go >ma4452/src/flags_test.go
cp ma4440/src/stock_test.go ma4452/src/flags_control_test.go
cd ma4452/src;gofmt -w "$tmp/unstamped.go" shape_test.go stock_test.go dirty_test.go full_control_test.go append_test.go append_control_test.go flags_test.go flags_control_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go stock_test.go dirty_test.go full_control_test.go append_test.go append_control_test.go flags_test.go flags_control_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run 'TestMA4430|TestMA4432|TestMA4446|TestMA4440' -v zeros3.go shape_test.go stock_test.go dirty_test.go full_control_test.go append_test.go append_control_test.go flags_test.go flags_control_test.go
 grep -q 'MA4430 policy-change' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-placement-append-resident-portfolio.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-placement-append-resident-portfolio.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-placement-append-resident-portfolio.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-placement-append-resident-portfolio.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-placement-append-resident-portfolio.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
