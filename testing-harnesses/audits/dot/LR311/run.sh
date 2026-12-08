#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr311";src="$r/ma632/composed"
python3 "$o/probe.py" "$o/trace.csv" >"$o/sim.tsv"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma632/composed-source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native";cp "$o/native_linux_test.go" lr311_native_linux_test.go
go test -v -run '^TestLR311NativePendingPage$' -count=8 . >"$o/native.log" 2>&1
