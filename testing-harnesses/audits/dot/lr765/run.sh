#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr765/run.exit ]||exit 0
test "$(cat lr752/run.exit)" = 0
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base=ma2508/tmp/base/zeros3.go
test "$(git hash-object "$base")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
printf '%s  lr752/tmp/cmake-4.2.3.tar.gz\n' 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9|sha256sum -c
python3 lr735/generate.py "$base" lr765/tmp/scanner.go
sed -i 's/^func main()/func originalScannerMain()/' lr765/tmp/scanner.go
python3 lr765/generate.py lr765/tmp/read.go
cp lr765/lab.go lr765/tmp/
go build -o lr765/tmp/probe lr765/tmp/{scanner,read,lab}.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr765/tmp/*.go lr735/raw/archives.sha256 lr752/tmp/cmake-4.2.3.tar.gz)"
run_phase cmake lr765/raw/cmake.log lr765/tmp/probe lr752/tmp/cmake-4.2.3.tar.gz lr735/fixture/cmake-4.3.6.tar.gz cmake
run_phase curl lr765/raw/curl.log lr765/tmp/probe lr735/fixture/curl-8.23.0.tar.gz lr735/fixture/curl-8.24.0.tar.gz curl
test "$(grep -h -c 'LR765 lane=' lr765/raw/{cmake,curl}.log|xargs)" = "15 15"
printf '0\n' >lr765/run.exit
