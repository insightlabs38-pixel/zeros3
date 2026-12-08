#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma633";src="$r/ma627/composed";b="$r/ma631"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA627_SEED="${MA627_SEED:-$r/ma627/seed/smoke}" MA631_SEED="${MA631_SEED:-$b/seed}"
(cd "$src";sha256sum -c "$r/ma627/composed-source.sha256")
(cd "$b/base";sha256sum -c "$b/base.source.sha256")
(cd "$MA631_SEED";sha256sum -c "$b/seed.sha256") >"$o/seed-verify.log"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$src/." "$o/native/"
cd "$o/native";python "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
gofmt -w zeros3.go;sha256sum -c "$o/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
rm -f ma631_healthy_apply_linux_test.go
cp "$b/ma631_healthy_apply_linux_test.go" .
go test -c -o "$o/native.test" >"$o/native.compile.log" 2>&1
"$o/native.test" -test.v -test.run '^(TestDF45ProducerIdentity|TestDF51EncoderGolden|TestMA631FailedApplyRefusal|TestMA627ApplyPaired)$' -test.count=1 >"$o/native.exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  wd="$b/base";bin="$b/base.test"
  if test "$a" = native;then wd="$o/native";bin="$o/native.test";fi
  cd "$wd"
  MA627_REVERSE=$((1-i)) GOMAXPROCS=1 taskset -c "${cpus[i]}" "$bin" -test.v -test.run '^TestMA631NativeThinApply$' >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
