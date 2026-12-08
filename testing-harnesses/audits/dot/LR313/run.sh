#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr313";src="$r/ma632/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR304_CORPUS="$r/lr297/corpus"
(cd "$src";sha256sum -c "$r/ma632/composed-source.sha256")
(cd "$r/lr297";sha256sum -c "$r/lr297/corpus.sha256") >"$o/corpus.log"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native";cp "$o/corpus_linux_test.go" lr313_corpus_linux_test.go
go test -v -run '^TestLR313NewKeyPricing$' -count=1 . >"$o/native.log" 2>&1
