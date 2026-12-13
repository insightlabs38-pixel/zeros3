#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr755/run.exit ]||exit 0
test "$(cat lr752/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
printf '%s  lr752/tmp/cmake-4.2.3.tar.gz\n' 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9|sha256sum -c
python3 lr735/generate.py "$base" lr755/tmp/scanner.go
sed -i 's/^func main()/func originalScannerMain()/' lr755/tmp/scanner.go
cp lr755/read.go lr755/tmp/
go build -o lr755/tmp/probe lr755/tmp/{scanner,read}.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr755/tmp/*.go lr735/raw/archives.sha256 lr752/tmp/cmake-4.2.3.tar.gz)"
run_phase cmake lr755/raw/cmake.log lr755/tmp/probe lr752/tmp/cmake-4.2.3.tar.gz lr735/fixture/cmake-4.3.6.tar.gz cmake
run_phase curl lr755/raw/curl.log lr755/tmp/probe lr735/fixture/curl-8.23.0.tar.gz lr735/fixture/curl-8.24.0.tar.gz curl
test "$(grep -h -c 'LR755 lane=' lr755/raw/{cmake,curl}.log|xargs)" = "18 18"
printf '0\n' >lr755/run.exit
