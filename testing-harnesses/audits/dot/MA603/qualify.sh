#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma603"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$o/native";sha256sum -c "$o/native.source.sha256"
go test -race -v -run '^(TestMA603NativeProofOrder|TestDF49GraphSnapshotDelete|TestDF49GraphConcurrentWrites)$' -count=1 >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/standalone" zeros3.go >"$o/build.log" 2>&1
(cd "$o";sha256sum standalone)> "$o/standalone.sha256"
