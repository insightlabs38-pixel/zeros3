#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_678_ROOT="$W"
P="$W/volchanged685-native";D=/tmp/zs-volchanged685-native;B=/tmp/zs-volchanged685.test;R=/tmp/zs-volchanged685-race.test;S=/tmp/zs-base163/zeros3.go
echo "unit=685 start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs685-replay-XXXX);cp "$S" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogNativeVolumeChanged685|BacklogVolumeChangedResize685|BacklogVolumeChangedCLI685|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=55 "$R" -test.run '^Test(BacklogNativeVolumeChanged685|BacklogVolumeChangedResize685|BacklogVolumeChangedCLI685)$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=685 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
