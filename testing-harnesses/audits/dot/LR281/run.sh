#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr281";p="$d/ma564"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"; test -s "$o/native/zeros3.go" || cp -al "$p/native/." "$o/native/"
cd "$o/native"; sha256sum -c "$p/raw/source.sha256"
cp "$o/code/lr281_exact_runs_linux_test.go" "$d/ma562/native/lr275_history_rank_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input" LR281_NGINX="$d/lr222/tmp/input"
(cd "$LR275_INPUT"; sha256sum *.tar.gz)
(cd "$LR281_NGINX"; sha256sum nginx-1.28.{2,3}.tar.gz)
"$d/toolchain/go/bin/go" test -c -o "$o/raw/lr281.test" >"$o/raw/compile.log" 2>&1
sha256sum "$o/raw/lr281.test" >"$o/raw/binary.sha256"
for id in $(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[-1])');do
 GOMAXPROCS=1 taskset -c "$id" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status;exec "$@"' _ "$o/raw/lr281.test" -test.run '^TestLR281ExactFingerprintRuns$' -test.v -test.count=1 >"$o/raw/pin-$id.log" 2>&1
done
