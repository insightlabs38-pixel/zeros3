#!/bin/bash
# Fresh reproduction with the final identical format assertion in both lanes.
# MA1668/run.sh resumes only the pending binary lane from the original run.
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df7778"; test "$(git hash-object "$base/zeros3.go")" = 4eda202b6796f965c3d532772ecff10648ae3a61
dst="$(mktemp -d "$PWD/ma1668/reproduction.XXXXXX")"
mkdir "$dst"/{src,tmp}
cp "$base/zeros3.go" ma1668/ma1668_test.go "$dst/src/"
python3 run-tools/extract-signed-fixture.py "$base" "$dst/src/audit_fixture_test.go"
cd "$dst/src"
go test -c -o ../tmp/analysis.test zeros3.go ma1668_test.go audit_fixture_test.go
../tmp/analysis.test -test.short -test.v -test.run '^TestMA1668SignedListProfiles$' -test.timeout 120s > ../native.log
for mode in on off;do
 go tool pprof -top -nodecount=20 ../tmp/analysis.test "../tmp/$mode-cpu.pb" >"../$mode-cpu.txt"
 go tool pprof -top -alloc_space -nodecount=20 -base "../tmp/$mode-before.pb" ../tmp/analysis.test "../tmp/$mode-after.pb" >"../$mode-alloc.txt"
done
