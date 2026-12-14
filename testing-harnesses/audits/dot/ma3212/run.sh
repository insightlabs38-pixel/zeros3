#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3212/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3209/run.exit)" = 0
test "$(git hash-object ma3209/src/zeros3.go)" = "$(cat ma3209/raw/engine.blob)"
test -f lr874/archive-inputs.sha256
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2500000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3212/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3212/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3212/src/$n";done
test ! -L ma3212/src/zeros3.go
cp ma3209/src/zeros3.go ma3212/src/zeros3.go
python3 ma3212/build-test.py ma3191/native_test.go ma3212/profile-body.in ma3212/src/audit_point_profile_test.go
sha256sum -c lr874/archive-inputs.sha256
export MA3212_ROOT="$r" MA3212_OUT="$r/ma3212/raw"
cd ma3212/src
gofmt -w audit_point_profile_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_point_profile_test.go ../../lr874/archive-inputs.sha256);$GOMAXPROCS"
run_phase build ../raw/build.log go test -c -o ../tmp/profile.test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/profile.test)"
run_phase profile ../raw/profile.log env GODEBUG=memprofilerate=4096 ../tmp/profile.test -test.short -test.v -test.run '^TestMA3212Attribution$' -test.timeout=280s
grep -q 'MA3212 actual delta roots=' ../raw/profile.log
for f in pin delta;do
 test -s "../raw/$f-before.pb.gz" && test -s "../raw/$f-after.pb.gz"
 go tool pprof -top -sample_index=alloc_space -base "../raw/$f-before.pb.gz" -nodecount=20 ../tmp/profile.test "../raw/$f-after.pb.gz" >"../raw/$f-top.txt"
done
printf '0\n' >../run.exit
