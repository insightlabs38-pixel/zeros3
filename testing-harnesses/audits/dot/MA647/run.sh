#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma647";src="$r/ma639/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
test "$(cat "$r/ma645/run.exit")" = 0 && test "$(cat "$r/ma644/abort-qualify.exit")" = 0
(cd "$src";sha256sum -c "$r/ma639/composed-source.sha256")
for a in base native;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a";cp "$o/maintenance_linux_test.go" ma647_maintenance_linux_test.go
 if test "$a" = native;then
  python3 "$r/ma644/prepare.py" "$src/zeros3.go" trial.go.bak
  python3 "$o/activate.py" trial.go.bak composed.go.bak
  inp=composed.go.bak
 else inp="$src/zeros3.go";fi
 python3 "$r/ma638/prepare.py" "$inp" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
 sha256sum zeros3.go >"$o/$a.instrumented.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 pin="${cpus[i]}";mkdir -p "$o/pin-$pin"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v=$a;act=0;test "$v" != alias || v=base;test "$v" != native || act=1
  cd "$o/$v"
  MA647_ACTIVE=$act GOMAXPROCS=1 taskset -c "$pin" "$o/$v.test" -test.v -test.run '^TestMA647RealMaintenanceReport$' -test.count=2 >"$o/pin-$pin/$a.log" 2>&1
 done
done
