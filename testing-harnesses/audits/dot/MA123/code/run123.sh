#!/usr/bin/env bash
set -euo pipefail
p="$d/ma123/tmp"
for m in base retain exact cover exact_retain cover_retain cover_retain_bypass; do
  for _ in $(seq 1 260); do test -x "$p/$m.test" && break; if grep -qs '^#' "$p/logs/build-$m.log"; then cat "$p/logs/build-$m.log"; exit 1; fi; sleep 1; done
  MA123_TRACE=1 GOMAXPROCS=4 GOGC=100 taskset -c 5-8 "$p/$m.test" -test.v -test.run '^TestMA123(Geometry|Parallel|FollowerEOF)$' > "$p/logs/test-$m.log" 2>&1
done
