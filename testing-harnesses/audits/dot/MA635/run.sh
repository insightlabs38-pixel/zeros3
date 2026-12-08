#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma635";src="$r/ma632/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma632/composed-source.sha256")
for a in base candidate;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a"
 cp "$o/fixture_linux_test.go" ma635_native_linux_test.go
 if test "$a" = candidate;then
  python "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
  sha256sum -c "$o/pinned-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 fi
 sha256sum zeros3.go >"$o/$a.source.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
 lazy=0;test "$a" != candidate||lazy=1
 MA635_LAZY=$lazy "$o/$a.test" -test.v -test.run '^(TestMA635.*|TestPackRun_.*|TestPackCompression_MixedObjectReadsAndRanges|TestDF45ProducerIdentity)$' -test.count=1 >"$o/$a.exact.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base candidate alias);if test "$i" = 1;then order=(alias candidate base);fi
 for a in "${order[@]}";do
  v=$a;test "$v" != alias || v=base
  cd "$o/$v";lazy=0;test "$a" != candidate||lazy=1
  MA635_LAZY=$lazy MA635_BENCH=1 GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA635WarmRange$' -test.count=1 >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
