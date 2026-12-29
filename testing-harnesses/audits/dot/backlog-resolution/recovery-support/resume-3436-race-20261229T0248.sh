#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
exec 9>/tmp/native-stage-0329.lock;flock 9
out=/tmp/zs-resume/studies/3436/out
if test -f "$out/qualification.exit";then exit 0;fi
build="$base/zs-native-stage-tmp/zeros3-independent.y6Iiss"
original=/tmp/zs-fat-projection3436.RQVIKe/zeros3.go
test "$(git hash-object "$original")" = "$(cat /tmp/zs-resume/studies/3434/out/final-engine.txt)"
test "$(git hash-object "$build/src/zeros3.go")" = "$(cat "$out/final-engine.txt")"
for stage in build panel producer-update;do test "$(cat "$out/$stage.exit")" = 0;done
cp "$out/race-build.txt" "$out/interrupted-race-build.txt"
printf '%s\n' 'Cloud execution session disconnected mid-build; retained exact owner and post-producer source, successful normal and producer receipts. Resume only race and replay.' > "$out/resumption.txt"
export GOTMPDIR="$build/run"
cd "$build/src"
run(){ local id=$1;shift;set +e;"$@" > "$out/$id.txt" 2>&1;local x=$?;set -e;echo "$x" > "$out/$id.exit";return "$x";}
run race-build go test -race -c -o "$build/test" *.go
run race env GOGC=90 "$build/test" -test.run '^TestBacklogNativeFATProjection3436$|^TestDF45ProducerIdentity$' -test.v -test.timeout=15m
grep -q '^--- PASS: TestBacklogNativeFATProjection3436 ' "$out/race.txt"
grep -q '^--- PASS: TestDF45ProducerIdentity ' "$out/race.txt"
diff -u --label a/zeros3.go "$original" --label b/zeros3.go zeros3.go > "$out/candidate.patch" || [[ $? = 1 ]]
mkdir -p "$build/replay";cp "$original" "$build/replay/zeros3.go"
(cd "$build/replay";patch --fuzz=0 -p1 < "$out/candidate.patch";cmp zeros3.go "$build/src/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go) > "$out/replay.txt"
echo 0 > "$out/qualification.exit"
rm -f "$build/test"
