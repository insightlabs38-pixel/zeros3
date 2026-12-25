#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_619_TS=/tmp/zs-ts528-corpus
P="$W/archivebase619-candidate";D=/tmp/zs-archivebase619-native;B=/tmp/zs-archivebase619.test
echo "unit=619 fixture_retry_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/retry-build.txt" 2>&1;r=$?;echo "$r">"$P/retry-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogArchiveBase619|BacklogArchiveBaseVector619|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o /tmp/zs-archivebase619-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 /tmp/zs-archivebase619-race.test -test.run '^TestBacklogArchiveBase619$/^4$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=619 fixture_retry_terminal=$(date -u +%FT%TZ) status=$r"
