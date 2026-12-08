#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr303"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
python "$r/ma629/extract.py" "$r/ma621/native/zeros3.go" "$r/ma626/native/zeros3.go" "$o/resolve.go"
gofmt -w "$o/"*.go
go build -o "$o/probe" "$o/resolve.go" "$o/probe.go" "$o/structures.go"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 GOMAXPROCS=1 MA629_REVERSE=$i taskset -c "${cpus[i]}" "$o/probe" >"$o/pin-${cpus[i]}.log"
done
