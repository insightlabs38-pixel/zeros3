#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr748/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
sha256sum -c lr737/raw/references.sha256
(cd lr735;sha256sum -c raw/references.sha256)
python3 lr736/generate.py "$base" lr748/tmp/planner.go
sed 's/^func main()/func originalResidencyMain()/' lr747/residency.go >lr748/tmp/residency.go
cp lr748/repeated.go lr748/tmp/
go build -o lr748/tmp/measure lr748/tmp/{residency,planner,repeated}.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr748/tmp/*.go lr735/raw/references.sha256 lr737/raw/references.sha256)"
for lane in plain gzip;do
 run_phase "$lane" "lr748/raw/$lane.log" lr748/tmp/measure "$lane"
 test "$(grep -c 'LR748 lane=' "lr748/raw/$lane.log")" = 20
done
printf '0\n' >lr748/run.exit
