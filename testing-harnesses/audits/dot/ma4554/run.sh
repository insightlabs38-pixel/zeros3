#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4554/run.exit || exit 0
test "$(cat ma4548/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-index-compact.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" MA4544_ROOT="$root/ma4554/stores"
mkdir -p ma4554/{src,raw,stores}
python3 ma4554/generate.py "$base" "$tmp/unstamped.go"
python3 ma4554/prepare.py ma4544/check.go ma4554/src/shape_test.go
python3 ma4552/prepare.py ma4442/check.go ma4554/src/signed_test.go
cd ma4554/src;gofmt -w "$tmp/unstamped.go" shape_test.go signed_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go signed_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestMA(4554CompactNative|4552SignedOffloadIndex)$' -v zeros3.go shape_test.go signed_test.go
done
mkdir -p ../tmp
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-compact-read-index.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-compact-read-index.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$base" ../candidate-compact-read-index.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-compact-read-index.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-compact-read-index.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
