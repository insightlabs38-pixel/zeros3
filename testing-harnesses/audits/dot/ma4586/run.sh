#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df119120/upstream/zeros3.go"
test "$(git hash-object "$base")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
test ! -f ma4586/run.exit || exit 0
test "$(cat ma4554/run.exit)" = 0
test "$(cat ma4546/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .33 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-cache-portfolio.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" MA4544_ROOT="$root/ma4586/stores"
mkdir -p ma4586/{probe,src,raw,tmp,stores}
python3 ma4546/generate.py "$base" "$tmp/first-probe.go" probe
sed -i 's/c.used-=c.m\[v\].bytes/c.used -= c.m[v].bytes/' "$tmp/first-probe.go"
python3 ma4554/generate.py "$tmp/first-probe.go" ma4586/probe/zeros3.go
python3 ma4546/test.py ma4544/check.go "$tmp/flight-probe.go" probe
python3 ma4586/prepare.py "$tmp/flight-probe.go" ma4586/probe/flight_test.go
(cd ma4586/probe
 gofmt -w zeros3.go flight_test.go
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go flight_test.go)"
 for p in probe probe-race;do
  args=();if [[ "$p" == probe-race ]];then args+=(-race);fi
  run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA4586VerifiedFlight$' zeros3.go flight_test.go
 done
)
python3 ma4546/generate.py "$base" "$tmp/first.go"
sed -i "s/c.used-=c.m\[v\].bytes/c.used -= c.m[v].bytes/" "$tmp/first.go"
python3 ma4554/generate.py "$tmp/first.go" "$tmp/unstamped.go"
python3 ma4546/test.py ma4544/check.go "$tmp/flight.go" clean
python3 ma4586/prepare.py "$tmp/flight.go" ma4586/src/flight_test.go
python3 ma4554/prepare.py ma4544/check.go ma4586/src/budget_test.go
sed -i 's/ok4544/ok4586Budget/g' ma4586/src/budget_test.go
python3 ma4552/prepare.py ma4442/check.go ma4586/src/signed_test.go
cd ma4586/src;gofmt -w "$tmp/unstamped.go" flight_test.go budget_test.go signed_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go flight_test.go budget_test.go signed_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestMA(4586|4554|4552)' zeros3.go flight_test.go budget_test.go signed_test.go
done
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "../raw/linux-$a.log" "../tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "../tmp/build-$a" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-offload-cache-portfolio.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-offload-cache-portfolio.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$base" ../candidate-offload-cache-portfolio.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-offload-cache-portfolio.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-offload-cache-portfolio.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
