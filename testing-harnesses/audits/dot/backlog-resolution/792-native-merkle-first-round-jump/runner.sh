#!/bin/bash
W="$1";G="$2";P="$W/projjump792-native";D=/tmp/zs-projjump792-native;B=/tmp/zs-projjump792.test;R=/tmp/zs-projjump792-race.test;S=/tmp/zs-base167/zeros3.go
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_792_ROOT="$W" ZEROS3_BACKLOG_792_GO="${G%/bin}" ZEROS3_BACKLOG_779_GO="${G%/bin}"
T='^Test(BacklogNativeProjJump792|BacklogNativeProjSigned792|DF45ProducerIdentity)$'
TR='^Test(BacklogNativeProjJump792|BacklogNativeProjSigned792)$'
if [ "${ZEROS3_792_RESUME_PANEL:-0}" = 1 ] && [ -x "$B" ] && [ "$(cat "$P/build.exit" 2>/dev/null)" = 0 ] && [ "$(cat "$P/exact-replay.exit" 2>/dev/null)" = 0 ] && [ "$(git hash-object "$D/zeros3.go")" = "$(cat "$P/engine-git.txt")" ];then
 r=0
else
if [ "${ZEROS3_792_RESUME_SETUP:-0}" = 1 ] && [ -x "$B" ] && [ "$(cat "$P/setup-build.exit" 2>/dev/null)" = 0 ];then r=0;else (cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit";fi
if [ "$r" = 0 ];then if [ "${ZEROS3_792_RESUME_IDENTITY:-0}" = 1 ] && [ "$(cat "$P/identity-update.exit" 2>/dev/null)" = 0 ];then r=0;else (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi;fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs792-replay-XXXX);cp "$S" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run "$T" -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=55 ZEROS3_792_RACE_SMALL=1 "$R" -test.run "$TR" -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=792 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
