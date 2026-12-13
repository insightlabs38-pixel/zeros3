#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr809/run.exit || exit 0
test "$(cat lr808/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr809/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=4 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export LR809_FIXTURE="$r/lr808/tmp/fixture"
test -f "$LR809_FIXTURE/.lr808-ready"
find "$LR809_FIXTURE/packs" -type f -print0 | sort -z | xargs -0 sha256sum >lr809/raw/input-packs.sha256
cmp lr808/raw/input-packs.sha256 lr809/raw/input-packs.sha256
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" lr809/src/;done
python3 lr809/diagnostic.py "$owner" lr809/src/zeros3.go
python3 lr809/harness.py lr808/pressure_test.go lr809/src/pressure_test.go
gofmt -w lr809/src/{pressure_test.go,zeros3.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr809/src/{zeros3.go,pressure_test.go,zeros3_test.go,zeros3_df72_test.go} lr809/raw/input-packs.sha256 lr809/run.sh);$GOMAXPROCS"
cd lr809/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 for pressure in quiet light burst;do
  for i in {0..5};do
   if ((i%2==0));then arms=(stock reserved);else arms=(reserved stock);fi
   for arm in "${arms[@]}";do
    env LR809_POLICY="$arm" LR809_LABEL="$arm" LR809_PRESSURE="$pressure" LR809_PAIR="$i" ../tmp/runner -test.v -test.run "^TestLR809OptionalReadPressure$" -test.timeout=100s
   done
  done
 done
 '
printf '0\n' >../run.exit
