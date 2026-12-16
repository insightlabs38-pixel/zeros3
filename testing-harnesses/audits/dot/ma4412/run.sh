#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4412/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4412/src ma4412/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
python3 ma4392/generate.py owner-df117118/upstream/zeros3.go "$tmp/unstamped.go"
cp ma4404/check.go ma4412/src/shape_test.go
cp ma4394/check.go ma4412/src/helpers_test.go
python3 ma4412/generate.py "$tmp/unstamped.go" ma4412/src/shape_test.go
cd ma4412/src;gofmt -w "$tmp/unstamped.go" shape_test.go helpers_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go helpers_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run 'TestMA4412' -v zeros3.go shape_test.go helpers_test.go
 grep -q 'MA4412 21 exact signed authoritative responses' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-authority-refold-bounded-bitmap.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-authority-refold-bounded-bitmap.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-authority-refold-bounded-bitmap.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-authority-refold-bounded-bitmap.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-authority-refold-bounded-bitmap.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
