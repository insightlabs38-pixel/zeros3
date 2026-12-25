#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/opaque1521-study";D="$W/fixture-tmp-1521/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1521 TMPDIR=/tmp/zs-runtime1521
cd "$D";set +e
go test -c -o /tmp/zs-runtime1521/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1521/panel -test.run '^TestBacklogOpaqueContinuation1521$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 /tmp/zs-runtime1521/panel -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/identity-update.txt" 2>&1;r=$?;echo "$r" > "$Q/identity-update.exit";[ "$r" = 0 ]||exit "$r"
rm -f /tmp/zs-runtime1521/panel
go test -race -c -o /tmp/zs-runtime1521/panel *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1521/panel -test.run '^TestBacklogOpaqueContinuation1521$|^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f /tmp/zs-runtime1521/panel;exit "$r"
