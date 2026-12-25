#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1523-study";D="$W/fixture-tmp-1523/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1523 TMPDIR=/tmp/zs-runtime1523
cd "$D";set +e
go test -c -o /tmp/zs-runtime1523/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1523/panel -test.run '^TestBacklogKinCopy1523$|^TestBacklogKinLifecycle1523$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 /tmp/zs-runtime1523/panel -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/identity-update.txt" 2>&1;r=$?;echo "$r" > "$Q/identity-update.exit";[ "$r" = 0 ]||exit "$r"
rm -f /tmp/zs-runtime1523/panel
go test -race -c -o /tmp/zs-runtime1523/panel *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
# Native scoped lifecycle and corrected small cap/corruption/whole controls in race;
# large allocation benchmark not repeated under race instrumentation.
GOGC=90 /tmp/zs-runtime1523/panel -test.run '^TestBacklogKinLifecycle1523$|^TestDF45ProducerIdentity$|^TestBacklogKinCopy1523/real-|^TestBacklogKinCopy1523/cap-rewrite$|^TestBacklogKinCopy1523/truncated$|^TestBacklogKinCopy1523/whole-prune$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f /tmp/zs-runtime1523/panel;exit "$r"
