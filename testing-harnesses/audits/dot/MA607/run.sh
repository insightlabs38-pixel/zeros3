#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d=$(dirname "$r");o="$r/ma607";control="$r/ma606"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$control/native";sha256sum -c "$control/native.source.sha256")
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$control/native/." "$o/native/"
cd "$o/native"
cp "$control/native/zeros3.go" own.go.tmp;mv own.go.tmp zeros3.go
cp "$o/code/ma605_tombstone_transient_linux_test.go" .
git apply --no-index "$o/code/ma607-dense-rows-over-unsorted-checks.patch"
sha256sum -c "$o/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
go test -c -o "$o/native.test" >"$o/native.compile.log" 2>&1
"$o/native.test" -test.run '^TestMA605FullProofWithTransientOrDeadRows$' -test.v -test.count=1 >"$o/fallback.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for a in "${order[@]}";do
  v="$a";test "$a" != alias||v=base;path="$o";if test "$v" = base;then path="$control";v=native;fi;cd "$path/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$path/$v.test" -test.run '^TestMA599WholeRetirementProof$' -test.v -test.count=1 >>"$raw/$a.log" 2>&1
 done
done
cd "$o/native"
"$o/native.test" -test.run '^(TestDF49Graph.*|TestDF45ProducerIdentity|TestC2StructuredDeltaBasesUseNativeRanges|TestMA603NativeProofOrder|TestMA606NativeProofBatch|TestE2E_FullLifecycle)$' -test.v -test.count=1 >"$o/scoped.log" 2>&1
