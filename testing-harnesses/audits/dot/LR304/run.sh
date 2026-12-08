#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr304";src="$r/ma628/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR304_CORPUS="$r/lr297/corpus" LR304_EXPORT="$o/manifests"
(cd "$r/lr297";sha256sum -c "$o/corpus.sha256") >"$o/corpus-verify.log"
(cd "$src";sha256sum -c "$r/ma628/composed-source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go" || cp -al "$src/." "$o/native/"
cd "$o/native"
rm -f lr304_native_density_linux_test.go;cp "$o/lr304_native_density_linux_test.go" .
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
"$o/native.test" -test.v -test.run '^TestLR304NativePackIndexBudget$' -test.count=1 >"$o/budget.log" 2>&1
(cd "$LR304_EXPORT";sha256sum *.rows)> "$o/manifests.sha256"
