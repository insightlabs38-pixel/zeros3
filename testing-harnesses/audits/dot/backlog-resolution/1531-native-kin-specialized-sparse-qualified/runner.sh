#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1531-study";D="$W/fixture-tmp-1531/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1531 TMPDIR=/tmp/zs-runtime1531
cd "$D";set +e
go test -c -o /tmp/zs-runtime1531/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1531/panel -test.run '^TestBacklogKinSpecialized1531$|^TestBacklogKinSpecializedScan1531$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 go test -run '^$' -fuzz '^FuzzKinSelected1528$' -fuzztime=45s -parallel=2 *.go > "$Q/fuzz.txt" 2>&1;r=$?;echo "$r" > "$Q/fuzz.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 /tmp/zs-runtime1531/panel -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/identity-update.txt" 2>&1;r=$?;echo "$r" > "$Q/identity-update.exit";[ "$r" = 0 ]||exit "$r"
rm -f /tmp/zs-runtime1531/panel
go test -race -c -o /tmp/zs-runtime1531/panel *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1531/panel -test.run '^TestBacklogKinSpecialized1531$|^TestDF45ProducerIdentity$|^FuzzKinSelected1528$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f /tmp/zs-runtime1531/panel;exit "$r"
