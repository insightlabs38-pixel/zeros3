#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr757/run.exit ]||exit 0
test "$(cat lr752/run.exit)" = 0
test "$(cat lr755/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=4 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
printf '%s  lr752/tmp/cmake-4.2.3.tar.gz\n' 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9|sha256sum -c
python3 lr735/generate.py "$base" lr757/tmp/scanner.go
sed -i 's/^func main()/func originalScannerMain()/' lr757/tmp/scanner.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr757/tmp/*.go lr735/raw/archives.sha256 lr752/tmp/cmake-4.2.3.tar.gz)"
cp lr757/gear_test.go lr757/tmp/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr757/tmp/*.go lr735/raw/archives.sha256 lr752/tmp/cmake-4.2.3.tar.gz);$GOMAXPROCS"
run_phase edges lr757/raw/edges.log go test -v -run '^TestLR757Edges$' -count=1 -timeout=60s lr757/tmp/*.go
LR757_FIXTURE="$PWD/lr752/tmp/cmake-4.2.3.tar.gz" run_phase cmake-old lr757/raw/cmake-old.log go test -v -run '^TestLR757NativeCorpora$' -count=1 -timeout=180s lr757/tmp/*.go
LR757_FIXTURE="$PWD/lr735/fixture/cmake-4.3.6.tar.gz" run_phase cmake-new lr757/raw/cmake-new.log go test -v -run '^TestLR757NativeCorpora$' -count=1 -timeout=180s lr757/tmp/*.go
LR757_FIXTURE="$PWD/lr735/fixture/curl-8.24.0.tar.gz" run_phase curl lr757/raw/curl.log go test -v -run '^TestLR757NativeCorpora$' -count=1 -timeout=180s lr757/tmp/*.go
test "$(grep -h -c 'LR757 rep=' lr757/raw/{cmake-old,cmake-new,curl}.log|xargs)" = "15 15 15"
printf '0\n' >lr757/run.exit
