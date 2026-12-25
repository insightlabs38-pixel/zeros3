#!/bin/bash
set -u
W="$1";G="$2";Q="$W/projsparse1191-native";D="$W/fixture-tmp-1191/src";B="$W/fixture-tmp-1191/testbin"
export GOTMPDIR="$W/fixture-tmp-1191/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1191_ROOT="$W"
cp "$Q/zeros3_backlog_projsparse1191_retention_test.go" "$D/"
cp "$Q/zeros3_backlog_identity_test.go" "$D/"
mkdir -p /tmp/zs-runtime1191
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -c "$@" -o "$B" *.go)> "$Q/$ST-build.txt" 2>&1;r=$?;echo "$r">"$Q/$ST-build.exit";test "$r" = 0 || exit "$r";}
run(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
 (cd "$D";GOTMPDIR=/tmp/zs-runtime1191 TMPDIR=/tmp/zs-runtime1191 GOGC="$1" "$B" -test.run "$2" -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B";}
ST=identity;build
(cd "$D";GOTMPDIR=/tmp/zs-runtime1191 TMPDIR=/tmp/zs-runtime1191 GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build;run 90 '^(TestDF45ProducerIdentity|TestBacklogProjectionSparse1191|TestBacklogProjectionSparse1191Warm|TestBacklogProjectionSparse1191Retention|TestFB16ProjectionRandomized)$'
ST=race;build -race;run 55 '^(TestBacklogProjectionSparse1191|TestBacklogProjectionSparse1191Warm|TestFB16ProjectionRandomized)$'
