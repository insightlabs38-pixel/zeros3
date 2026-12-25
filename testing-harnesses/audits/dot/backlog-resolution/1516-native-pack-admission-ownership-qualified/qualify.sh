#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/packheld1516-study";D="$W/fixture-tmp-1516-final/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1516-final TMPDIR=/tmp/zs-runtime1516-final
cd "$D";set +e
go test -c -o /tmp/zs-runtime1516-final/panel *.go > "$Q/final-build.txt" 2>&1; r=$?;echo "$r" > "$Q/final-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1516-final/panel -test.run '^TestBacklogNativePackHeld1516$' -test.v -test.timeout=10m > "$Q/final-panel.txt" 2>&1; r=$?;echo "$r" > "$Q/final-panel.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 /tmp/zs-runtime1516-final/panel -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/identity-update.txt" 2>&1;r=$?;echo "$r" > "$Q/identity-update.exit";[ "$r" = 0 ]||exit "$r"
rm -f /tmp/zs-runtime1516-final/panel
go test -race -c -o /tmp/zs-runtime1516-final/panel *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1516-final/panel -test.run '^TestBacklogNativePackHeld1516$|^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f /tmp/zs-runtime1516-final/panel;exit "$r"
