#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma636"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR304_CORPUS="$r/lr297/corpus"
(cd "$r/lr297";sha256sum -c "$r/lr304/corpus.sha256") >"$o/corpus-verify.log"
for a in base candidate;do
 src="$r/ma635/$a";(cd "$src";sha256sum -c "$r/ma635/$a.source.sha256")
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a";cp "$r/lr304/lr304_native_density_linux_test.go" .;cp "$o/corpus_linux_test.go" ma636_corpus_linux_test.go
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 dir="$o/pin-${cpus[i]}";mkdir -p "$dir"
 order=(base candidate alias);if test "$i" = 1;then order=(alias candidate base);fi
 for a in "${order[@]}";do
  v=$a;test "$v" != alias || v=base
  cd "$o/$v"
  MA636_REVERSE=$i GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^TestMA636SignedCorpus$' -test.count=1 >"$dir/$a.log" 2>&1
 done
done
