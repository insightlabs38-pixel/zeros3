#!/bin/bash
W="$1";G="$2";Q="$W/streamgolombread1154-native";D="$W/fixture-tmp-1154/src";B="$W/fixture-tmp-1154/testbin"
export GOTMPDIR="$W/fixture-tmp-1154/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1154_ROOT="$W" ZEROS3_BACKLOG_1129_ROOT="$W"
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c "$@" -o "$B" *.go)> "$Q/$ST-build.txt" 2>&1;r=$?;echo "$r">"$Q/$ST-build.exit";test "$r" = 0 || exit "$r";}
ST=identity;build
(cd "$D";TMPDIR="$W/fixture-tmp-1154/runtime" GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build
(cd "$D";TMPDIR="$W/fixture-tmp-1154/runtime" GOGC=90 "$B" -test.run '^(TestDF45ProducerIdentity|TestBacklogStreamGolombRead1154Exact|TestBacklogStreamGolombRead1154Native|TestBacklogStreamSeries1129)$' -test.v -test.timeout=25m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=race;build -race
(cd "$D";TMPDIR="$W/fixture-tmp-1154/runtime" GOGC=55 ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY=1 "$B" -test.run '^(TestBacklogStreamGolombRead1154Exact|TestBacklogStreamGolombRead1154Native|TestBacklogStreamSeries1129)$' -test.v -test.timeout=25m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";rm -f "$B";exit "$r"
