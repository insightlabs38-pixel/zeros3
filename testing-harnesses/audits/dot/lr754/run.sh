#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr754/run.exit ]||exit 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
sha256sum -c lr737/raw/references.sha256
(cd lr735;sha256sum -c raw/references.sha256)
python3 lr736/generate.py "$base" lr754/tmp/planner.go
sed 's/^func main()/func originalResidencyMain()/' lr747/residency.go >lr754/tmp/residency.go
sed "s/^func main()/func originalEncodeMain()/" lr753/encode.go >lr754/tmp/encode.go
cp lr754/narrow.go lr754/tmp/
go build -o lr754/tmp/measure lr754/tmp/{residency,planner,encode,narrow}.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr754/tmp/*.go lr735/raw/references.sha256 lr737/raw/references.sha256)"
for lane in plain gzip;do
 run_phase "$lane" "lr754/raw/$lane.log" lr754/tmp/measure "$lane"
 test "$(grep -c 'LR754 lane=' "lr754/raw/$lane.log")" = 20
done
printf '0\n' >lr754/run.exit
