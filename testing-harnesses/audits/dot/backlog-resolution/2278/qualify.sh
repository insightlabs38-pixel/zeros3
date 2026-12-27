#!/bin/bash
set -euo pipefail
base=/tmp/zs-base191/zeros3.go
study=$(realpath "$1")
out="$study/out";mkdir -p "$out"
test "$(git hash-object "$base")" = 6979dffec88f1e4946e7871ea151e20dbf449f52
test "$(sha256sum "$study/old/1499.zip" | cut -d' ' -f1)" = f1c18b9e5b2884e35c6f664107463026c3fb3540a285aa2f6d6a24199891ab0e
build=$(mktemp -d "${TMPDIR:-/tmp}/zeros3-1499.XXXXXX")
trap 'rm -rf -- "$build"' EXIT
mkdir "$build/src" "$build/run"
cp "$base" "$build/src/zeros3.go"
cp "$study"/old/*_test.go "$build/src/"
cp /tmp/zs-resume/producer_guard_test.go "$build/src/producer_guard_test.go"
cp /tmp/zs-resume/owner_helpers1467_test.go "$build/src/owner_helpers_test.go"
export ZEROS3_DF191_SOURCE="$base" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$build/run"
cd "$build/src";patch --fuzz=0 -p1 < "$study/old/candidate.patch" > "$out/apply.txt"
test "$(git hash-object zeros3.go)" = 2d39ad9b3cec7b15e05e67f7c2e4d99c22407021
go version > "$out/go-version.txt"
sha256sum "$base" "$study/old/1499.zip" "$study/old/candidate.patch" *_test.go > "$out/inputs.sha256"
run(){ local id=$1;shift;set +e;"$@" > "$out/$id.txt" 2>&1;local x=$?;set -e;echo "$x" > "$out/$id.exit";return "$x"; }
edge='^TestBacklogMultipartTrimConcurrent1499$|^TestBacklogMultipartRevocation1476$|^TestBacklogMultipartCancel1476$'
run build go test -c -o "$build/test" *.go
run edge env GOGC=90 "$build/test" -test.run "$edge" -test.v -test.timeout=12m
for rep in 0 1 2;do
 if ((rep%2==0));then arms="stock candidate";else arms="candidate stock";fi
 for arm in $arms;do
  run "resource-$rep-$arm" env ZEROS3_1493_MODE="$arm" GOGC=90 "$build/test" -test.run '^TestBacklogMultipartResource1493$' -test.v -test.timeout=12m
 done
done
run producer-update env ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$build/test" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m
rm "$build/test"
git hash-object zeros3.go > "$out/final-engine.txt"
run race-build go test -race -c -o "$build/test" *.go
run race env GOGC=90 "$build/test" -test.run "$edge|^TestDF45ProducerIdentity$" -test.v -test.timeout=15m
for name in TestBacklogMultipartTrimConcurrent1499 TestBacklogMultipartRevocation1476 TestBacklogMultipartCancel1476 TestDF45ProducerIdentity;do grep -Fq -- "--- PASS: $name " "$out/race.txt";done
diff -u --label a/zeros3.go "$base" --label b/zeros3.go zeros3.go > "$out/candidate.patch" || [[ $? = 1 ]]
mkdir "$build/replay";cp "$base" "$build/replay/zeros3.go"
(cd "$build/replay";patch --fuzz=0 -p1 < "$out/candidate.patch";cmp zeros3.go "$build/src/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go) > "$out/replay.txt"
echo 0 > "$out/qualification.exit"
