#!/bin/bash
# Resume only the timed-out race/replay phase; exact earlier normal and producer receipts retained.
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]]
exec 9>/tmp/native-stage-0329.lock; flock 9
base=/tmp/zs-base235/zeros3.go;study=$PWD/studies/2490;out=$study/out-race-resume
mkdir -p "$out"
[[ $(git hash-object "$base") == 1baf52aba7b0f17a40d9b176629462465becff13 && $(cat "$study/out/panel.exit") == 0 && $(cat "$study/out/producer-update.exit") == 0 && $(cat "$study/out/race.exit") == 2 ]]
sha256sum "$base" "$study/native.patch" "$study/regression_test.go" "$study/regression-race-short.go.part" producer_guard235_test.go owner_helpers1467_test.go "$study/stock_oracle_test.go" > "$out/inputs.sha256"
go version > "$out/go-version.txt"
build=$(mktemp -d "$TMPDIR/zeros3-hc-resume.XXXXXX"); trap 'rm -rf -- "$build"' EXIT; mkdir "$build/src" "$build/run"
cp "$base" "$build/src/zeros3.go"; cp producer_guard235_test.go "$build/src/producer_guard_test.go"; cp owner_helpers1467_test.go "$build/src/owner_helpers_test.go"; cp "$study/stock_oracle_test.go" "$build/src/"; cp "$study/regression-race-short.go.part" "$build/src/regression_test.go"
cd "$build/src"; patch --fuzz=0 -p1 < "$study/native.patch" > "$out/apply.txt"
[[ $(git hash-object zeros3.go) == $(cat "$study/out/pre-engine.txt") ]]
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$build/run"
run(){ local id=$1;shift;set +e; "$@" > "$out/$id.txt" 2>&1;local x=$?;set -e;echo "$x" > "$out/$id.exit";return "$x"; }
run build go test -c -o "$build/test" *.go
run producer-update env ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$build/test" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m
[[ $(git hash-object zeros3.go) == $(cat "$study/out/final-engine.txt") ]]
git hash-object zeros3.go > "$out/final-engine.txt"
rm "$build/test";run race-build go test -race -c -o "$build/test" *.go
run race env GOGC=90 "$build/test" -test.short -test.run '^TestBacklogNativeBoundedHC2490$|^TestDF45ProducerIdentity$' -test.v -test.timeout=35m
grep -Fq -- '--- PASS: TestBacklogNativeBoundedHC2490 ' "$out/race.txt"; grep -Fq -- '--- PASS: TestDF45ProducerIdentity ' "$out/race.txt"
diff -u --label a/zeros3.go "$base" --label b/zeros3.go zeros3.go > "$out/candidate.patch" || [[ $? = 1 ]]
mkdir "$build/replay";cp "$base" "$build/replay/zeros3.go"; (cd "$build/replay";patch --fuzz=0 -p1 < "$out/candidate.patch";cmp zeros3.go "$build/src/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go) > "$out/replay.txt"
echo 0 > "$out/qualification.exit"
