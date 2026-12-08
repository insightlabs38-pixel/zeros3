#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma637"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR304_CORPUS="$r/lr297/corpus"
cd "$o/native";sha256sum -c "$o/source.sha256"
MA635_LAZY=1 go test -race -v -count=1 -run '^(TestMA637.*|TestMA635(WarmRange|InitialSnapshotOnMiss)|TestPackRun_ConcurrentReadersAndHTTP|TestPackRun_RangesMatchOrdinaryReads|TestPackCompression_MixedObjectReadsAndRanges|TestDF23RemoteSpanRaw)$' . >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/zeros3" zeros3.go >"$o/build.log" 2>&1
sha256sum "$o/zeros3" >"$o/build.sha256"
cp "$r/lr304/lr304_native_density_linux_test.go" .;cp "$r/ma636/corpus_linux_test.go" ma636_corpus_linux_test.go
go test -c -o "$o/corpus.test" >"$o/corpus.compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 GOMAXPROCS=1 MA636_REVERSE=$i taskset -c "${cpus[i]}" "$o/corpus.test" -test.v -test.run '^TestMA636SignedCorpus$' -test.count=1 >"$o/pin-${cpus[i]}/corpus.log" 2>&1
done
