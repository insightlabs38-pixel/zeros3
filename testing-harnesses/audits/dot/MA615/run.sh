#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma615";prev="$r/ma613"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
for a in base native;do
 (cd "$prev/$a";sha256sum -c "$prev/$a.source.sha256")
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$prev/$a/." "$o/$a/"
 cp "$o/ma615_pair_linux_test.go" "$o/$a/"
 if test "$a" = base;then cp "$o/ma615_export_seed_linux_test.go" "$o/$a/";fi
 cd "$o/$a"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
if ! test -s "$o/golden.sha256";then
 mkdir -p "$o/gold"
 cd "$o/base"
 MA615_EXPORT="$o/gold" "$o/base.test" -test.v -test.run '^TestMA615ExportNativeSeeds$' -test.count=1 >"$o/export.log" 2>&1
 (cd "$o/gold";find . -type f -print0|sort -z|xargs -0 sha256sum) >"$o/golden.sha256"
fi
( cd "$o/gold";sha256sum -c "$o/golden.sha256" ) >"$o/golden-verify.log"
sha256sum "$o/golden.sha256"|sed 's# .*#  golden.sha256#' >"$o/golden-manifest.sha256"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  order=(base native alias alias native base)
  if test "$i" = 1;then order=(alias native base base native alias);fi
  for j in "${!order[@]}";do
    arm="${order[j]}";v="$arm";test "$arm" != alias||v=base
    raw="$o/confirm-$((j<3?1:2))/pin-${cpus[i]}";mkdir -p "$raw"
    cd "$o/$v";bin="$o/$v.test"
    GOMAXPROCS=1 MA615_GOLD="$o/gold" MA615_REVERSE=$i taskset -c "${cpus[i]}" "$bin" -test.run '^TestMA615PairedExactRotation$' -test.v -test.count=1 >"$raw/$arm.log" 2>&1
  done
done
(cd "$o/gold";sha256sum -c "$o/golden.sha256") >"$o/golden-post.log"
