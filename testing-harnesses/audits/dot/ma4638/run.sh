#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df119120/upstream"
test "$(git hash-object "$pin/zeros3.go")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4638/run.exit || exit 0
test "$(cat ma4620/run.exit)" = 0
test "$(git hash-object ma4620/src/zeros3.go)" = "$(cat ma4620/raw/engine.blob)"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=on GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-recent-release-limit.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
out="$root/ma4638";mkdir -p "$out/raw" "$tmp/src"
for f in "$pin"/*;do
 [[ "${f##*/}" == zeros3.go ]] || ln -s -- "$f" "$tmp/src/${f##*/}"
done
cp "$out/check.go" "$tmp/src/zeros3_ma4638_test.go"
cd "$tmp/src"
gofmt -w zeros3_ma4638_test.go
for arm in stock candidate;do
 src="$pin/zeros3.go";expect=0
 if [[ "$arm" == candidate ]];then src="$root/ma4620/src/zeros3.go";expect=1;fi
 cp "$src" zeros3.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4638_test.go);$(sha256sum "$root/owner-df119120/manifest.json")"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="$arm-$p"
  run_phase "$phase" "$out/raw/$phase.log" env MA4638_EXPECT_RETRY="$expect" go test "${args[@]}" -count=1 -v -run '^TestMA4638SignedReleaseAtCap$' .
 done
done
printf '0\n' >"$out/run.exit"
