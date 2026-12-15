#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3464/run.exit || exit 0
test "$(cat ma3461/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
mkdir -p ma3464/{raw,src,tmp}
{ bash ma3434/prepare.sh; bash ma3446/prepare.sh; } >ma3464/raw/fixture-setup.log 2>&1
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3464/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3464/src/;done
python3 ma3464/generate.py ma3382/upstream/zeros3.go ma3464/src/zeros3.go
cp ma3464/ma3464_test.go ma3464/src/audit_profile_test.go
cd ma3464/src
gofmt -w zeros3.go audit_profile_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json ../../ma3434/SHA256SUMS ../../ma3446/SHA256SUMS zeros3.go audit_profile_test.go);$GOMAXPROCS"
export MA3464_CURL="$r/ma3434/fixture" MA3464_CMAKE="$r/ma3446/fixture"
run_executable_phase build ../raw/build.log ../tmp/profile.test go test -c -o ../tmp/profile.test
for family in curl cmake;do
    for suffix in cpu before after;do
       if ! test -s "../raw/$family.$suffix.pprof";then
          rm -f -- "../raw/$family.log.$family.sha256"
       fi
    done
    run_phase "$family" "../raw/$family.log" env "MA3464_FAMILY=$family" ../tmp/profile.test -test.short -test.v -test.run '^TestMA3464WholeDeltaProfile$' -test.count=1 -test.timeout=420s
    grep -q 'MA3464 exact' "../raw/$family.log"
    go tool pprof -top -nodecount=32 -cum ../tmp/profile.test "../raw/$family.cpu.pprof" >"../raw/$family.cpu-text.txt"
    go tool pprof -top -nodecount=32 -sample_index=alloc_space -base "../raw/$family.before.pprof" ../tmp/profile.test "../raw/$family.after.pprof" >"../raw/$family.alloc-text.txt"
done
printf '0\n' >../run.exit
