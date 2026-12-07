#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma605"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$o/native";sha256sum -c "$o/native.source.sha256"
go test -race -v -run '^(TestMA605FullProofWithTransientOrDeadRows|TestMA599WholeRetirementProof|TestDF49GraphConcurrentWrites|TestDF49GraphTransientRoots)$' -count=1 >"$o/race.log" 2>&1
