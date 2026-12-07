#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma606";p="$o/code"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
for v in base native;do
 mkdir -p "$o/$v";test -s "$o/$v/zeros3.go"||cp -al "$r/ma603/native/." "$o/$v/"
 cd "$o/$v";cp "$r/ma603/native/zeros3.go" one.go.tmp;mv one.go.tmp zeros3.go
 cp "$p/ma606_production_batch_linux_test.go" .
 if test "$v" = native;then
  git apply --no-index "$p/ma606-shallow-batch-over-selected.patch"
  sha256sum -c "$o/pinned-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 else
  echo '565b2261dd48714e02bc1eeb98540d00a4a9a7d78d435b0c553696ad324178d2  zeros3.go'|sha256sum -c
 fi
 sha256sum zeros3.go >"$o/$v.source.sha256"
 go test -c -o "$o/$v.test" >"$o/$v.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 log="$o/panel-$i";mkdir -p "$log"
 order=(base native alias alias native base);if test "$i" = 1;then order=(alias native base base native alias);fi
 for a in "${order[@]}";do
  v="$a";test "$a" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.run '^TestMA606NativeProofBatch$' -test.v -test.count=1 >>"$log/$a.log" 2>&1
 done
done
cd "$o/native"
"$o/native.test" -test.run '^(TestC2StructuredDeltaBasesUseNativeRanges|TestDF45ProducerIdentity|TestDF49Graph.*|TestVerify_DeepWholeObjectDigest.*)$' -test.v -test.count=1 >"$o/scoped.log" 2>&1
