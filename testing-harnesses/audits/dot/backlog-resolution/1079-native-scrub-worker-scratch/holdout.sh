#!/bin/bash
set -e
W="$1";G="$2";Q="$W/scrubscratch1079-native";D=/tmp/zs-scrubscratch1079-src;B=/tmp/zs-scrubscratch1079-holdout.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR="$W/fixture-tmp-1079/gotmp" ZEROS3_BACKLOG_1079_ROOT="$W"
cp "$Q/zeros3_backlog_scrubscratch1079_holdout_test.go" "$D/"
for mode in ordinary race; do
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 args=(); [ "$mode" != race ] || args=(-race)
 set +e
 (cd "$D";go test -c "${args[@]}" -o "$B" *.go) >"$Q/holdout-$mode-build.txt" 2>&1
 r=$?;echo "$r">"$Q/holdout-$mode-build.exit";[ "$r" = 0 ] || exit "$r"
 (cd "$D";TMPDIR=/tmp GOGC=60 "$B" -test.run '^TestBacklogScrubScratch1079Holdout$' -test.v -test.timeout=20m)> "$Q/holdout-$mode.txt" 2>&1
 r=$?;echo "$r">"$Q/holdout-$mode.exit";rm -f "$B";[ "$r" = 0 ] || exit "$r"
 set -e
done
