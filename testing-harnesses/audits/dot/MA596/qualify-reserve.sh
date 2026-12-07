#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d=$(dirname "$r");o="$r/retire-resume"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$o/reserve";sha256sum -c "$o/reserve.source.sha256"
go test -race -v -run '^(TestMA599WholeRetirementProof|TestDF49GraphConcurrentWrites|TestDF49GraphMatchesFullScan)$' -count=1 >"$o/reserve.race.log" 2>&1
go vet . >"$o/reserve.vet.log" 2>&1
go build -o "$o/reserve-alone" zeros3.go >"$o/reserve.build.log" 2>&1
(cd "$o";sha256sum reserve-alone) >"$o/reserve.standalone.sha256"
