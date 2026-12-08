#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma628"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR302_SEED="${LR302_SEED:-$r/ma627/seed/scale/loose}"
out="$o/physical";mkdir -p "$out"
for a in base native;do
 cd "$o/$a"
 sha256sum -c "$o/$a.source.sha256"
 cp "$o/ma628_reload_linux_test.go" .
 go test -c -o "$out/$a.test" >"$out/$a.compile.log" 2>&1
done
cpu=$(python3 -c 'import os;print(min(os.sched_getaffinity(0)))')
for a in base native alias;do
 v=$a;test "$a" != alias || v=base
 cd "$o/$v"
 ZEROS3_LOCATOR_RESIDENT=128 MA628_SPILL=1 GOMAXPROCS=1 taskset -c "$cpu" "$out/$v.test" -test.v -test.run '^TestMA628ActualApply$' >"$out/spill-$a.log" 2>&1
done
