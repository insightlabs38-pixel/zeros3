#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr315";src="$r/ma637/native"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR304_CORPUS="$r/lr297/corpus" LR315_DEMAND_ONLY=1
(cd "$src";sha256sum -c "$r/ma637/source.sha256")
(cd "$r/lr297";sha256sum -c "$r/lr304/corpus.sha256") >"$o/corpus.log"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
python3 "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
cp "$o/native_linux_test.go" lr315_native_linux_test.go
go test -v -run '^TestLR315RecordRealRemoteCachePages$' -count=1 . >"$o/native.log" 2>&1
