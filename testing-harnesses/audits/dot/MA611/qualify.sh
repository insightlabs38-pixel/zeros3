#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma611"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$o/native";sha256sum -c "$o/native.source.sha256"
match='^(TestMA611Manifest.*|TestDF49GraphMatchesFullScan|TestDF49GraphConcurrentWrites|TestDF49ExplicitAuditCatchesDrift|TestDF48MemoDamageDetectedWithinRotation|TestDF45ProducerIdentity|TestE2E_FullLifecycle|TestSnapshotRestore_DeepVerifyGreenAfterRestore)$'
"$o/native.test" -test.v -test.count=1 -test.run "$match" >"$o/qualification.log" 2>&1
go test -race -v -run '^(TestMA611Manifest.*|TestDF49GraphConcurrentWrites|TestDF48MemoDamageDetectedWithinRotation)$' -count=1 >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/standalone" zeros3.go >"$o/build.log" 2>&1
(cd "$o";sha256sum standalone)> "$o/standalone.sha256"
