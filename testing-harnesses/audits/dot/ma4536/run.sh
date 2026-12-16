#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df117118/upstream/zeros3.go"
test "$(git hash-object "$base")" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4536/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-root-pressure.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
mkdir -p ma4536/{raw,src}
python3 ma4528/generate.py "$base" "$tmp/prior.go"
gofmt -w "$tmp/prior.go"
python3 ma4536/generate.py "$tmp/prior.go" "$tmp/unstamped.go"
cp ma4528/check.go ma4536/src/roots_test.go
sed 's/const ma4534PressureFixed = false/const ma4534PressureFixed = true/' ma4534/check.go >ma4536/src/model_test.go
printf 'package main\nconst ma4528Candidate=true\n' >ma4536/src/arm_test.go
cd ma4536/src;gofmt -w "$tmp/unstamped.go" *.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ./*_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run 'TestMA4528|TestMA4534' -v zeros3.go *_test.go
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" zeros3.go >../candidate-root-cache-pressure.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$base" >../reverse-root-cache-pressure.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$base" ../candidate-root-cache-pressure.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-root-cache-pressure.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$base"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-root-cache-pressure.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
