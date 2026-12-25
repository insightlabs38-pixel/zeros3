#!/bin/bash
W="$1";G="$2";P="$W/listdisk993-native";D=/tmp/zs-listdisk993-src;B="$W/fixture-tmp-993/race.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_993_ROOT="$W"
# Derived cache only, under the serial native lock; source and receipts untouched.
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
export GOTMPDIR="$W/fixture-tmp-993/gotmp";mkdir -p "$GOTMPDIR"
(cd "$D";go test -c -race -o "$B" *.go) >"$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-993" GOGC=55 ZEROS3_993_SMALL=1 "$B" -test.run '^(TestBacklogListDisk993|TestAuditHistorySiblingOwnership|TestAuditHistoryPersistedLiveness|TestAuditRawHistoryLegacyAndSequence|TestAuditHistoryPointOverlayPrecedence)$' -test.v -test.timeout=20m)> "$P/race.txt" 2>&1;r=$?;echo "$r">"$P/race.exit";rm -f "$B";exit "$r"
