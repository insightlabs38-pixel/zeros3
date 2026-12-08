#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr309";src="$r/ma632/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR304_CORPUS="$r/lr297/corpus"
(cd "$r/lr297";sha256sum -c "$r/lr304/corpus.sha256") >"$o/corpus-verify.log"
(cd "$src";sha256sum -c "$r/ma632/composed-source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
python "$r/lr307/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
gofmt -w zeros3.go;sha256sum -c "$r/lr307/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum -c "$r/lr307/native.source.sha256"
rm -f lr304_native_density_linux_test.go lr309_native_linux_test.go trace_linux_test.go
cp "$r/lr304/lr304_native_density_linux_test.go" "$o/trace_linux_test.go" .
python "$o/fixture.py" "$r/lr307/lr307_native_linux_test.go" lr309_native_linux_test.go
gofmt -w lr309_native_linux_test.go
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 GOMAXPROCS=1 LR309_REVERSE=$i taskset -c "${cpus[i]}" "$o/native.test" -test.v -test.run '^TestLR309HotPackLocality$' -test.count=1 >"$o/pin-${cpus[i]}.log" 2>&1
done
