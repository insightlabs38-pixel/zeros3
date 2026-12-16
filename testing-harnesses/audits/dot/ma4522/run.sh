#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4522/run.exit || exit 0
test "$(cat ma4520/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4518_FIXTURE="$root/lr1102/fixtures" MA4520_ROOT="$root/ma4522/stores"
mkdir -p ma4522/{src,raw,stores}
python3 ma4490/manifest.py lr1102/raw/files.jsonl "$MA4518_FIXTURE" >/dev/null
tmp="$(mktemp -d /tmp/zs-concat-index.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
python3 ma4522/generate.py "$base" "$tmp/unstamped.go"
cp ma4514/scout.go ma4522/src/scout.go
cp ma4494/check.go ma4522/src/geometry_test.go
cp ma4520/check.go ma4522/src/shape_test.go
cp ma4522/offset_test.go ma4522/src/offset_test.go
cd ma4522/src;gofmt -w "$tmp/unstamped.go" ./*_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go scout.go ./*_test.go ../../lr1102/raw/files.jsonl)"
for p in focus race;do
 args=();pattern='TestMA4520|TestMA4522'
 if [[ "$p" == race ]];then args+=(-race);pattern='TestMA4520|TestMA4522MembershipIntervals';fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run "$pattern" zeros3.go scout.go *_test.go
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-concat-sparse-member-offsets.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-concat-sparse-member-offsets.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$base" ../candidate-concat-sparse-member-offsets.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-concat-sparse-member-offsets.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-concat-sparse-member-offsets.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
