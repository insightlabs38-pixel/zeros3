#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3259/run.exit || exit 0
. ./run-tools/run_phase.sh
bash ma3259/reconstruct.sh >ma3259/raw/root-verify.log
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2300000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3259/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=90 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3259/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3259/src/$n";done
for n in zeros3.go zeros3_df97_test.go zeros3_df98_test.go;do test ! -L "ma3259/src/$n";cp "ma3259/upstream/$n" "ma3259/src/$n";done
cd ma3259/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_df9{6,7,8}_test.go);$GOMAXPROCS"
targets='^(TestDF9[78].*|TestDF96(BackgroundLoadsProbeOnly|ProbeOnlyContext)|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=330s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=380s
for p in focus race;do test "$(grep -c '^--- PASS: TestDF9[78]' "../raw/$p.log")" = 12;done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
