#!/bin/bash
set -euo pipefail
N=$1;SELECT=$2; R=/tmp/zs-resume; Q="$R/studies/$N"; BASE=/tmp/zs-base203/zeros3.go; D="$Q/src"
[ "$(git hash-object "$BASE")" = 9cb43f3406708eaf6931edd6bacb4a437a1b434d ]
mkdir -p "$D" "$R/cache" "$R/runtime-$N"
cp "$BASE" "$D/zeros3.go"
(cd "$D"; patch --fuzz=0 -p1 < "$Q/native.patch" > "$Q/apply.txt")
cp "$R/"{producer_guard_test.go,owner_helpers1467_test.go} "$D/"
cp "$Q/regression_test.go" "$D/"
[ ! -f "$Q/stock_oracle_test.go" ] || cp "$Q/stock_oracle_test.go" "$D/"
export PATH="$3:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE="$R/cache" TMPDIR="$R/runtime-$N" GOTMPDIR="$R/runtime-$N"
cd "$D"
run() { local name="$1";shift; set +e; "$@" > "$Q/$name.txt" 2>&1;local x=$?;set -e;echo "$x" > "$Q/$name.exit";return "$x"; }
B="$R/runtime-$N/test"
git hash-object zeros3.go > "$Q/pre-engine.txt"
run build go test -c -o "$B" *.go
run panel env GOGC=90 "$B" -test.run "$SELECT" -test.v -test.timeout=15m
run producer-update env ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m
rm -f "$B"
git hash-object zeros3.go > "$Q/final-engine.txt"
run race-build go test -race -c -o "$B" *.go
run race env GOGC=90 "$B" -test.run "$SELECT|^TestDF45ProducerIdentity$" -test.v -test.timeout=15m
rm -f "$B"
diff -u --label a/zeros3.go "$BASE" --label b/zeros3.go zeros3.go > "$Q/candidate.patch" || [ "$?" = 1 ]
r=$(mktemp -d /tmp/zs-replay.XXXX);trap 'rm -f "$r/zeros3.go";rmdir "$r"' EXIT;cp "$BASE" "$r/zeros3.go"
(cd "$r";patch --fuzz=0 -p1 < "$Q/candidate.patch";cmp zeros3.go "$D/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go) > "$Q/replay.txt"
echo "qualified $N"
