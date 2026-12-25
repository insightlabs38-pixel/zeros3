#!/bin/bash
W="$1";G="$2";P="$W/datasetgroup1034-study";D=/tmp/zs-datasetgroup1034-qual;B="$W/fixture-tmp-1034/qual.test";T=/tmp/zs1034-fixtures
mkdir -p "$T"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1034_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
# The prior exact binary already passed identity and integrated view, only
# ComposeCuts encountered ext4's unmodified reserve floor. Reuse binary.
(cd "$D";TMPDIR="$T" GOGC=90 "$B" -test.run '^TestDF172ComposeCuts$' -test.v -test.timeout=20m)>"$P/tmpfs-compose.txt" 2>&1;r=$?;echo "$r">"$P/tmpfs-compose.exit";test "$r" = 0 || exit "$r";rm -f "$B"
export GOTMPDIR="$W/fixture-tmp-1034/gotmp"
(cd "$D";go test -c -race -o "$B" *.go)>"$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$T" GOGC=55 "$B" -test.run '^(TestDF172ComposeCuts|TestBacklogDatasetGroup1034Integration)$' -test.v -test.timeout=20m)>"$P/race.txt" 2>&1;r=$?;echo "$r">"$P/race.exit";rm -f "$B";exit "$r"
