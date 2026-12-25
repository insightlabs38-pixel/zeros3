#!/bin/bash
W="$1";G="$2";Q="$W/maskedcursor1173-native";D="$W/fixture-tmp-1173";B="$D/testbin"
export GOTMPDIR="$D/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1173_ROOT="$W"
for variant in stock candidate;do
 # Only regenerable compiler artifacts, while holding serial lock.
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
 git hash-object "$D/$variant/zeros3.go">"$Q/$variant-engine.txt"
 (cd "$D/$variant";go test -c -o "$B" *.go)> "$Q/$variant-build.txt" 2>&1;r=$?;echo "$r">"$Q/$variant-build.exit";test "$r" = 0 || exit "$r"
 (cd "$D/$variant";GOTMPDIR="$D/runtime" TMPDIR="$D/runtime" GOGC=90 ZEROS3_BACKLOG_1173_VARIANT="$variant" "$B" -test.run '^TestBacklogMaskedCursor1173(Direct|Native)$' -test.v -test.timeout=20m)> "$Q/$variant-panel.txt" 2>&1;r=$?;echo "$r">"$Q/$variant-panel.exit";rm -f "$B";test "$r" = 0 || exit "$r"
done
