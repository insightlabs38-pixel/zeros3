#!/bin/bash
W="$1";G="$2";P="$W/listdisk993-native";D=/tmp/zs-listdisk993-src;B="$W/fixture-tmp-993/qual.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_993_ROOT="$W"
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -c "$@" -o "$B" *.go) > "$P/$ST-build.txt" 2>&1;r=$?;echo "$r">"$P/$ST-build.exit";test "$r" = 0 || exit "$r"; }
ST=identity-update;build
(cd "$D";TMPDIR="$W/fixture-tmp-993" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build
(cd "$D";TMPDIR="$W/fixture-tmp-993" GOGC=90 ZEROS3_993_SMALL=1 "$B" -test.run '^(TestBacklogListDisk993|TestAuditHistorySiblingOwnership|TestAuditHistoryPersistedLiveness|TestAuditRawHistoryLegacyAndSequence|TestAuditHistoryPointOverlayPrecedence|TestDF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;build -race
(cd "$D";TMPDIR="$W/fixture-tmp-993" GOGC=55 ZEROS3_993_SMALL=1 "$B" -test.run '^(TestBacklogListDisk993|TestAuditHistorySiblingOwnership|TestAuditHistoryPersistedLiveness|TestAuditRawHistoryLegacyAndSequence|TestAuditHistoryPointOverlayPrecedence)$' -test.v -test.timeout=20m)> "$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";rm -f "$B";exit "$r"
