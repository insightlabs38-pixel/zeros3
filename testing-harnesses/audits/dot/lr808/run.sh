#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr808/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr808/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=4 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" lr808/src/;done
python3 lr808/diagnostic.py "$owner" lr808/src/zeros3.go
gofmt -w lr808/{pressure_test.go,src/zeros3.go}
cp lr808/pressure_test.go lr808/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr808/src/{zeros3.go,pressure_test.go,zeros3_test.go,zeros3_df72_test.go});$GOMAXPROCS"
export LR808_FIXTURE="$r/lr808/tmp/fixture"
cd lr808/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
if [[ ! -f "$LR808_FIXTURE/.lr808-ready" ]];then
 if [[ -d "$LR808_FIXTURE" ]];then mv -- "$LR808_FIXTURE" "$LR808_FIXTURE.partial.$(date +%s)";fi
 rm -f ../raw/fixture.log.fixture.sha256
 mkdir -p "$LR808_FIXTURE"
 run_phase fixture ../raw/fixture.log env LR808_BUILD="$LR808_FIXTURE" ../tmp/runner -test.v -test.run '^TestLR808Fixture$' -test.timeout=130s
 touch "$LR808_FIXTURE/.lr808-ready"
fi
find "$LR808_FIXTURE/packs" -type f -print0 | sort -z | xargs -0 sha256sum >../raw/input-packs.sha256
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../raw/input-packs.sha256 ../run.sh ../tmp/runner)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 for pressure in quiet light burst;do
  for i in {0..5};do
   if ((i%2==0));then arms=(stock reserved);else arms=(reserved stock);fi
   for arm in "${arms[@]}";do
    env LR808_POLICY="$arm" LR808_LABEL="$arm" LR808_PRESSURE="$pressure" LR808_PAIR="$i" ../tmp/runner -test.v -test.run "^TestLR808OptionalReadPressure$" -test.timeout=100s
   done
  done
 done
 '
printf '0\n' >../run.exit
