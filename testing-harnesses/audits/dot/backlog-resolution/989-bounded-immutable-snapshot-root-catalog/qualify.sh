#!/bin/bash
W="$1";G="$2";P="$W/snapcatalog989-native";D=/tmp/zs-snapcatalog989-qual;B="$W/fixture-tmp-989/qual.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_989_ROOT="$W"
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
  (cd "$D";go test -c "$@" -o "$B" *.go) > "$P/$ST-build.txt" 2>&1;r=$?;echo "$r">"$P/$ST-build.exit";if [ "$r" != 0 ];then exit "$r";fi; }
ST=identity-update;build
(cd "$D";TMPDIR="$W/fixture-tmp-989" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build
(cd "$D";TMPDIR="$W/fixture-tmp-989" GOGC=90 ZEROS3_989_PRESSURE=1 "$B" -test.run '^(TestBacklogSnapCatalog989|TestDF93SnapshotRootMemo|TestDF93StatsSnapshotRoots|TestDF104ScanSnapshotTables|TestDF45ProducerIdentity)$' -test.v -test.timeout=30m)> "$P/$ST.txt" 2>&1;r=$?;echo "$r">"$P/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;build -race
(cd "$D";TMPDIR="$W/fixture-tmp-989" GOGC=55 ZEROS3_989_LOW_BUDGET=1 "$B" -test.run '^(TestBacklogSnapCatalog989|TestDF93SnapshotRootMemo|TestDF93StatsSnapshotRoots|TestDF104ScanSnapshotTables)$' -test.v -test.timeout=30m)> "$P/$ST-low.txt" 2>&1;r=$?;echo "$r">"$P/$ST-low.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-989" GOGC=55 ZEROS3_989_PRESSURE=1 "$B" -test.run '^TestBacklogSnapCatalog989$' -test.v -test.timeout=30m)> "$P/$ST-pressure.txt" 2>&1;r=$?;echo "$r">"$P/$ST-pressure.exit";rm -f "$B";exit "$r"
