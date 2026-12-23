#!/bin/bash
# One deliberately primed hit opportunity. Memory samples cover process
# startup and data preparation too. CPU sampling covers only the serving loop.
set -euo pipefail
prof=$(mktemp -d "${TMPDIR:?}/longprof.XXXXXX")
export PRIME_LONG=1 OBSERVE_LONG=1 CASES=bulk/0/1/112
for bin in "$@"; do
 echo "binary=$bin"
 PROFILE=$prof/cpu "$bin" -test.run '^TestAstraLab$' -test.memprofile "$prof/heap" -test.memprofilerate 65536
 go tool pprof -top -nodecount=12 "$bin" "$prof/cpu"
 go tool pprof -top -alloc_space -nodecount=15 -nodefraction=0 "$bin" "$prof/heap"
 go tool pprof -alloc_space -top -nodefraction=0 -nodecount=8 -focus '^zeros3\.\(\*longReader\)\.next$' "$bin" "$prof/heap"
done
