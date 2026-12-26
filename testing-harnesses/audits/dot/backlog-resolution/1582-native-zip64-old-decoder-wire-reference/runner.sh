#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1582-study";B=/tmp/zs-runtime1582/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1582 TMPDIR=/tmp/zs-runtime1582 ZEROS3_1567_FIXTURES="$W/zip1567-fixtures" ZEROS3_1573_FIXTURES="$W/zip1573-fixtures"
export ZEROS3_1582_WORK="$(mktemp -d /tmp/zs-runtime1582/store.XXXX)"
set +e
for arm in write read;do
 D="$W/fixture-tmp-1582-$arm/src";cd "$D";go test -c -o "$B" *.go > "$Q/$arm-build.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm-build.exit";[ "$r" = 0 ]||exit "$r"
 ZEROS3_1582_ARM="$arm" GOGC=90 "$B" -test.run '^TestBacklogZip64Wire1582$' -test.v -test.timeout=15m > "$Q/$arm.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
done
rm -rf -- "$ZEROS3_1582_WORK" # only generated owned fixture store, all proof receipts logged
