#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma646";src="$r/ma639/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" LR304_CORPUS="$r/lr297/corpus" MA646_SEEDS="$o/seeds"
(cd "$src";sha256sum -c "$r/ma639/composed-source.sha256")
(cd "$r/lr297";sha256sum -c "$r/lr304/corpus.sha256") >"$o/corpus.log"
for a in base native;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a"
 cp "$r/lr304/lr304_native_density_linux_test.go" .;cp "$o/native_linux_test.go" ma646_native_linux_test.go
 if test "$a" = native;then python3 "$o/prepare.py" "$src/zeros3.go" plain.go.bak; inp=plain.go.bak;else inp="$src/zeros3.go";fi
 python3 "$o/profile.py" "$inp" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
 sha256sum zeros3.go >"$o/$a.instrumented.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
cd "$o/base"
MA646_CREATE=1 "$o/base.test" -test.v -test.run '^TestMA646BuildSharedSeeds$' -test.count=1 >"$o/seed.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}";mkdir -p "$o/pin-$pin"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v=$a;test "$v" != alias || v=base
  cd "$o/$v"
  MA646_REVERSE=$i GOMAXPROCS=1 taskset -c "$pin" "$o/$v.test" -test.v -test.run '^TestMA646DryOwnership$' -test.count=1 >"$o/pin-$pin/$a.log" 2>&1
 done
done
