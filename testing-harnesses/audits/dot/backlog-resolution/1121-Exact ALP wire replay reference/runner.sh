#!/bin/bash
W="$1";G="$2";P="$W/alpreplay1121-study";D="$W/fixture-tmp-1121/src";B="$W/fixture-tmp-1121/testbin"
# The prerequisite is a completed semantic comparison with the exact PLAIN oracle.
if test "$(cat "$W/alp1120-study/panel.exit" 2>/dev/null)" != 0; then echo "Prerequisite 1120 not yet passed; defer, never claim wire replay" > "$P/deferred.txt"; exit 2; fi
export GOTMPDIR="$W/fixture-tmp-1121/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1120_FIXTURE="$W/alp1120-study/corpus/alp_extended.zstd.parquet"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR=/tmp GOGC=90 "$B" -test.run '^TestBacklogALPReplay1121$' -test.v -test.timeout=12m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
