#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr300";src="$r/ma607";corp="$r/lr297"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
(cd "$corp";sha256sum -c corpus.sha256)
mkdir -p "$o/native" "$o/rows";test -s "$o/native/zeros3.go"||cp -al "$src/native/." "$o/native/"
cp "$o/lr300_native_rows_linux_test.go" "$o/native/"
cd "$o/native"
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
LR300_CORPUS="$corp/corpus" LR300_ROWS="$o/rows" "$o/native.test" -test.v -test.run '^TestLR300ExtractNativeRetentionRows$' -test.count=1 >"$o/exact.log" 2>&1
cd "$o"
( cd rows;sha256sum *.tsv ) >rows.sha256
python3 analyze.py rows "$r/lr297-result-stage/testing-harnesses/audits/dot/LR297/retention.tsv" >limited-streams.tsv
