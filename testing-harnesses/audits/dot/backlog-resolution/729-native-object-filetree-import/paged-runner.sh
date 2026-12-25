#!/bin/bash
set -eu
W="$1";G="$2";P="$W/objecttree729-native";D=/tmp/zs-objecttree729-native
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_729_ROOT="$W"
R=/tmp/zs-objecttree729-race.test; B=/tmp/zs-objecttree729-paged.test
T='^TestBacklogObjectTreeLifecycle729Paged$'
# Existing race binary normally includes the new paged test; check explicitly.
if ! "$R" -test.list "$T" | grep -q '^TestBacklogObjectTreeLifecycle729Paged$';then
 (cd "$D";go test -race -c -o "$R" *.go) > "$P/paged-race-build.txt" 2>&1
fi
(cd "$D";GOGC=55 "$R" -test.run "$T" -test.v -test.timeout=15m)> "$P/paged-race.txt" 2>&1
echo 0 > "$P/paged-race.exit"
(cd "$D";go test -c -o "$B" *.go)> "$P/paged-build.txt" 2>&1
echo 0 > "$P/paged-build.exit"
(cd "$D";GOGC=90 "$B" -test.run "$T" -test.v -test.timeout=15m)> "$P/paged-normal.txt" 2>&1
echo 0 > "$P/paged-normal.exit"
