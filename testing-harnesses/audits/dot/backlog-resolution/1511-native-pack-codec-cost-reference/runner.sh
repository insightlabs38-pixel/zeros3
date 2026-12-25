#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/packcodec1511-study";D="$W/fixture-tmp-1511/src";B=/tmp/zs-runtime1511/testbin
export ZEROS3_1511_GOROOT="$(dirname "$G")" ZEROS3_1511_ARM64=/tmp/zs-runtime1511/arm64-local PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1511 TMPDIR=/tmp/zs-runtime1511
cd /tmp/zs-runtime1511
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$ZEROS3_1511_ARM64" arm-source.go > "$Q/arm-build.txt" 2>&1 || unset ZEROS3_1511_ARM64
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogPackCodec1511$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";[ "$r" = 0 ]||exit "$r"
for x in code stock;do
 ZEROS3_1511_PROFILE=$x ZEROS3_1511_PROFILE_PATH="$Q/$x.pb.gz" GOGC=90 "$B" -test.run '^TestBacklogPackCodec1511$' -test.v -test.timeout=10m > "$Q/profile-$x.txt" 2>&1;r=$?;echo "$r" > "$Q/profile-$x.exit";[ "$r" = 0 ]||exit "$r"
 go tool pprof -top -nodecount=30 "$B" "$Q/$x.pb.gz" > "$Q/$x-top.txt" 2>&1
done
rm -f "$B"
