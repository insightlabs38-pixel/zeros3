#!/bin/bash
W="$1";G="$2";P="$W/ckingest707-native";D=/tmp/zs-ckingest707-native;B=/tmp/zs-ckingest707.test;R=/tmp/zs-ckingest707-race.test;S=/tmp/zs-base163/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
export ZEROS3_BACKLOG_707_BASE="$W/fused684-study/qkv.safetensors" ZEROS3_BACKLOG_707_INSTRUCT="$W/fused688-native/instruct-qkv.safetensors"
T='^Test(BacklogNativeCheckpointIngest707|BacklogCheckpointIngest(Lifecycle|External)707|DF45ProducerIdentity)$'
TR='^Test(BacklogNativeCheckpointIngest707|BacklogCheckpointIngestLifecycle707)$'
(cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit"
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs707-replay-XXXX);cp "$S" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then
 FIX=$(mktemp -d /tmp/zs707-safetensors-fixture-XXXX);echo "$FIX">"$P/official-fixture-dir.txt"
 (cd "$D";GOGC=90 ZEROS3_BACKLOG_707_EXPORT="$FIX" "$B" -test.run "$T" -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
fi
if [ "$r" = 0 ];then
 PYTHONPATH=/tmp/zs-safetensors-700 python "$P/official-reader.py" "$ZEROS3_BACKLOG_707_BASE" "$FIX" > "$P/official-reader-panel.txt" 2>&1;r=$?;echo "$r">"$P/official-reader-panel.exit"
fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=55 "$R" -test.run "$TR" -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=707 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
