#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma982/run.exit ] && [ "$(cat ma982/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma982/run.exit.tmp; mv ma982/run.exit.tmp ma982/run.exit' EXIT
bash ma981/materialize.sh
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
python3 ma982/fixtures.py >ma982/raw/fixtures.log
sha256sum ma982/data/*.db >ma982/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma982/tmp"
cp ma879/pristine/*_test.go ma982/src/
cp df6566/pristine/{go.mod,*_test.go} ma982/src/
python3 ma982/generate.py
gofmt -w ma982/src/{zeros3.go,ma982_test.go}
(cd ma982/src;go test -short -run '^TestMA982SQLiteConstructor$' -count=1 -v -timeout=180s)>ma982/raw/matrix.log 2>&1
