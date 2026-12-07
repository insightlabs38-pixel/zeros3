#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma579";p="$d/ma573"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/micro"
(cd "$p/native";sha256sum -c "$p/raw/source.sha256")
(cd "$o/preview";sha256sum -c "$o/raw/pinned-pregen.sha256")
python3 "$o/code/freeze_string_parsers.py" "$p/native/zeros3.go" "$o/preview/zeros3.go" "$o/micro/parsers.go"
cp "$o/code/uuid_parity_test.go" "$o/micro/"
cd "$o/micro"
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
"$d/toolchain/go/bin/go" test -c -o "$o/raw/parsers.test" parsers.go uuid_parity_test.go
for id in $(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[-1])');do
 taskset -c "$id" "$o/raw/parsers.test" -test.v -test.bench '^BenchmarkUUIDFrozen$' -test.count=6 -test.benchtime=120ms >"$o/raw/pin-$id.log" 2>&1
done
