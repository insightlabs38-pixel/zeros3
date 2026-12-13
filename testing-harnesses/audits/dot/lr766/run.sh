#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f lr766/run.exit ]||exit 0
base=ma2601/original/zeros3.go
test "$(git hash-object "$base")" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
(cd lr737/fixture;sha256sum -c ../raw/archives.sha256)
printf '%s  lr752/tmp/cmake-4.2.3.tar.gz\n' 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9|sha256sum -c
python3 lr735/generate.py "$base" lr766/tmp/scanner.go
sed -i 's/^func main()/func originalScannerMain()/' lr766/tmp/scanner.go
python3 lr766/generate.py "$base" lr766/tmp/whole.go
cp lr766/release.go lr766/tmp/
go build -o lr766/tmp/probe lr766/tmp/*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr766/tmp/*.go lr766/score.py lr736/measure.py lr735/raw/archives.sha256 lr737/raw/archives.sha256)"
run_phase real-curl lr766/raw/curl.json lr766/tmp/probe lr737/fixture/curl-*.tar.gz
run_phase real-cmake lr766/raw/cmake.json lr766/tmp/probe lr752/tmp/cmake-4.2.3.tar.gz lr735/fixture/cmake-4.3.{5,6}.tar.gz
run_phase score lr766/raw/score.csv python3 lr766/score.py lr766/raw/{curl,cmake}.json
printf '0\n' >lr766/run.exit
