#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1606-study";B=/tmp/zs-runtime1606/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1606 TMPDIR=/tmp/zs-runtime1606 ZEROS3_1590_FIXTURES="$W/zip1590-fixtures"
# Use the actually qualified producer-updated 1599 source, never a different candidate or cumulative branch.
[ "$(cat "$W/zip1599-study/race.exit")" = 0 ];[ "$(git hash-object "$W/fixture-tmp-1599-final/src/zeros3.go")" = "$(cat "$W/zip1599-study/final-engine.txt")" ];[ "$(git hash-object /tmp/zs-base199/zeros3.go)" = 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e ]
cp "$W/fixture-tmp-1599-final/src/zeros3.go" "$W/fixture-tmp-1606-write/src/zeros3.go";cp /tmp/zs-base199/zeros3.go "$W/fixture-tmp-1606-read/src/zeros3.go"
{ git hash-object "$W/fixture-tmp-1606-write/src/zeros3.go"; git hash-object "$W/fixture-tmp-1606-read/src/zeros3.go"; } > "$Q/engine-pins.txt"
export ZEROS3_1606_WORK="$(mktemp -d /tmp/zs-runtime1606/store.XXXX)"
set +e
for arm in write read;do
 D="$W/fixture-tmp-1606-$arm/src";cd "$D";go test -c -o "$B" *.go > "$Q/$arm-build.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm-build.exit";[ "$r" = 0 ]||exit "$r"
 ZEROS3_1606_ARM="$arm" GOGC=90 "$B" -test.run '^TestBacklogOpaqueWire1606$' -test.v -test.timeout=15m > "$Q/$arm.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
done
rm -rf -- "$ZEROS3_1606_WORK" # generated scratch native fixture only after exact proof
