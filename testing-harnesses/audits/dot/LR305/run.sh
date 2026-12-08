#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr305";rows="$r/lr304/manifests"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOTOOLCHAIN=local
(cd "$rows";sha256sum -c "$r/lr304/manifests.sha256") >"$o/row-verify.log"
go build -o "$o/codec" "$o/main.go"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 GOMAXPROCS=1 LR305_REVERSE=$i taskset -c "${cpus[i]}" "$o/codec" "$rows" >"$o/pin-${cpus[i]}.log"
done
