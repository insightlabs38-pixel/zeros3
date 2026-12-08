#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma621";s="$r/df51-port";src="$r/ma618"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" MA616_GOLD="$r/ma616/gold"
test "$(git hash-object "$s/df51-raw.go")" = 883f48cbf5364399c1f8487c0a75565fb8511c17
test "$(git hash-object "$s/zeros3_df51_test.go")" = d9abd16dad86cf6c6c70932e9f8ed93f8d7cd1c4
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
python3 "$o/port.py" "$src/native/zeros3.go" "$r/df50-raw.go" "$s/df51-raw.go" "$o/native/source.tmp" >"$o/merge.log"
cd "$o/native"
mv source.tmp zeros3.go
gofmt -w zeros3.go;sha256sum -c "$o/pinned-pregen.sha256"
cp "$s/zeros3_df51_test.go" .
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
pattern='^(TestDF51.*|TestDF50(SourceDigest|GuardFallsBack|PrecisePurgeOnPrune|ConcurrentPurge)|TestDF45ProducerIdentity|TestDF46(ColdCarryTransports|ColdCarryRefusesDamage|SelectKeep)|TestDF47(PresetKeep|PlainCarry|CtxCover)|TestDF49Graph.*|TestMA611Manifest.*|TestMA618DryPlanNativeExact|TestTierRebalance_(DryRunThenApplyOnLooseChunks|MixedPacksAreRewritten|MultipartRootsStaySafe|SharedCheckpointBlocksStayHot)|TestC2StructuredDeltaBasesUseNativeRanges|TestE2E_FullLifecycle|TestSnapshotRestore_DeepVerifyGreenAfterRestore)$'
"$o/native.test" -test.v -test.run "$pattern" -test.count=1 >"$o/exact.log" 2>&1
go test -race -v -run '^(TestDF51.*|TestDF49GraphConcurrentWrites|TestDF50ConcurrentPurge|TestMA618DryPlanNativeExact|TestMA611Manifest.*)$' -count=1 >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/standalone" zeros3.go >"$o/build.log" 2>&1
(cd "$o";sha256sum standalone)> "$o/standalone.sha256"
