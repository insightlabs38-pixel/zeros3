#!/bin/bash
set -euo pipefail
# Explicit opt-in for current-owner requalification; MA2370 already qualified the mechanism.
if [[ ${MA4558_REVALIDATE:-0} != 1 ]]; then exit 0; fi
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4558/run.exit || exit 0
test "$(cat ma4552/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-edge-plan.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
mkdir -p ma4558/{stock,probe,src,raw,tmp}
python3 ma4552/prepare.py ma4442/check.go "$tmp/existing.go"
for arm in stock probe;do (
 python3 ma4558/generate.py "$base" "ma4558/$arm/zeros3.go" "$arm"
 python3 ma4558/prepare.py "$tmp/existing.go" "ma4558/$arm/signed_test.go" "$arm"
 cd "ma4558/$arm";gofmt -w zeros3.go signed_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go signed_test.go)"
 for p in focus race;do
  args=();if [[ "$p" == race ]];then args+=(-race);fi
  phase="$arm-$p"
  run_phase "$phase" "../raw/$phase.log" go test "${args[@]}" -count=1 -v -run '^TestMA4558SignedPlan$' zeros3.go signed_test.go
 done
);done
for p in focus race;do
 a="$(sed -En 's/.*MA4558 plan (arm=[0-9]+).* (partial=[0-9]+ ranges=[0-9]+ hash=[a-f0-9]+)$/\1 \2/p' "ma4558/raw/stock-$p.log")"
 b="$(sed -En 's/.*MA4558 plan (arm=[0-9]+).* (partial=[0-9]+ ranges=[0-9]+ hash=[a-f0-9]+)$/\1 \2/p' "ma4558/raw/probe-$p.log")"
 test -n "$a";test "$a" = "$b"
done
python3 ma4558/generate.py "$base" "$tmp/unstamped.go" clean
python3 ma4558/prepare.py "$tmp/existing.go" ma4558/src/signed_test.go clean
cd ma4558/src;gofmt -w "$tmp/unstamped.go" signed_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go signed_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestMA4558SignedPlan$' -v zeros3.go signed_test.go
done
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-prefetch-edge.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-prefetch-edge.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$base" ../candidate-prefetch-edge.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-prefetch-edge.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-prefetch-edge.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
