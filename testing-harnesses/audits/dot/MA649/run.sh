#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma649";src="$r/ma639/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" MA646_SEEDS="$r/ma646/seeds"
test -x "$r/ma646/base.test" && test -x "$r/ma646/native.test"
(cd "$src";sha256sum -c "$r/ma639/composed-source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native"
python3 "$o/prepare.py" "$src/zeros3.go" direct.go.bak
python3 "$r/ma646/profile.py" direct.go.bak tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
sha256sum zeros3.go >"$o/direct.instrumented.sha256"
cp "$r/lr304/lr304_native_density_linux_test.go" .;cp "$r/ma646/native_linux_test.go" ma646_native_linux_test.go
go test -c -o "$o/direct.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}";mkdir -p "$o/pin-$pin"
 order=(base direct combined alias);if test "$i" = 1;then order=(alias combined direct base);fi
 for a in "${order[@]}";do
  case "$a" in
   base|alias) b="$r/ma646/base.test";cd "$r/ma646/base";;
   direct) b="$o/direct.test";cd "$o/native";;
   combined) b="$r/ma646/native.test";cd "$r/ma646/native";;
  esac
  MA646_REVERSE=$i GOMAXPROCS=1 taskset -c "$pin" "$b" -test.v -test.run '^TestMA646DryOwnership$' -test.count=1 >"$o/pin-$pin/$a.log" 2>&1
 done
done
