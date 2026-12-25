#!/bin/bash
set -u
W="$1";G="$2";Q="$W/projadapt1196-native";D="$W/fixture-tmp-1196/src";B="$W/fixture-tmp-1196/testbin"
export GOTMPDIR="$W/fixture-tmp-1196/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1196_ROOT="$W"
cp "$Q/zeros3_fb16_projection_normal1191_test.go" "$D/"
cp "$Q/zeros3_backlog_identity_test.go" "$D/"
mkdir -p /tmp/zs-runtime1196
build(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -c "$@" -o "$B" *.go)> "$Q/$ST-build.txt" 2>&1;r=$?;echo "$r">"$Q/$ST-build.exit";test "$r" = 0 || exit "$r";}
run(){ find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
 (cd "$D";GOTMPDIR=/tmp/zs-runtime1196 TMPDIR=/tmp/zs-runtime1196 GOGC="$1" "$B" -test.run "$2" -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B";}
ST=identity;build
(cd "$D";GOTMPDIR=/tmp/zs-runtime1196 TMPDIR=/tmp/zs-runtime1196 GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=20m)> "$Q/$ST.txt" 2>&1;r=$?;echo "$r">"$Q/$ST.exit";test "$r" = 0 || exit "$r";rm -f "$B"
ST=qual;build;export ZEROS3_FB16_SCALE=1000000;run 90 '^(TestDF45ProducerIdentity|TestBacklogProjectionAdaptive1196|TestBacklogProjectionAdaptive1196Dense|TestFB16ProjectionRandomized|TestFB16ProjectionWireScale)$'
unset ZEROS3_FB16_SCALE
ST=race;build -race;run 55 '^(TestBacklogProjectionAdaptive1196|TestBacklogProjectionAdaptive1196Dense|TestFB16ProjectionRandomized)$'
