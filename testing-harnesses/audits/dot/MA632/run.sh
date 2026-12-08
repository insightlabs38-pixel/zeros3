#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma632";src="$r/ma628/composed";gold="$r/ma616/gold"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}"
(cd "$src";sha256sum -c "$r/ma628/composed-source.sha256")
(cd "$gold";sha256sum -c "$r/ma616/gold.sha256") >"$o/old-gold-verify.log"
for a in base native;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a";cp "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
 if test "$a" = native;then
  python "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
  sha256sum -c "$o/pinned-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
  rm -f ma632_scope_linux_test.go;cp "$o/ma632_scope_linux_test.go" .
 fi
 sha256sum zeros3.go >"$o/$a.source.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
 "$o/$a.test" -test.v -test.run '^(TestMA632.*|TestMA627ApplyPaired|TestTierPolicy_.*|TestDF45ProducerIdentity)$' -test.count=1 >"$o/$a.exact.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v=$a;test "$v" != alias || v=base
  cd "$o/$v"
  MA620_GOLD="$gold" MA620_REVERSE=$i GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA620FullDryRunPaired$' >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
