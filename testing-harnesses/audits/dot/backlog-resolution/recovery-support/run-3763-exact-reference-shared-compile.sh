#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3763/out/qualification.exit;then exit 0;fi
for n in 3745 3747 3752 3755 3759;do if test -f "studies/$n/out/qualification.exit";then exit 0;fi;done
out=/tmp/zs-resume/studies/3763/out
w=$(mktemp -d "$TMPDIR/refs3763.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/src" "$w/run"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
# Each fixture preparation is the same as the individual runner. Any failure before
# build leaves all individual references available. Do not turn a shared failure into a gate skip.
for f in manifest holdout native-fixture;do if ! test -f "studies/3744/out/$f.json";then gzip -dc "studies/3744/out/$f.json.gz" > "studies/3744/out/$f.json";fi;done
python studies/3744/export_native.py studies/3744/out/manifest.json studies/3744/out/holdout.json "$base" > "$w/puffer.json"
cmp studies/3744/out/native-fixture.json "$w/puffer.json"
python studies/3747/restore.py studies/3747/out/producer.json "$base/zs-wal3747" studies/3747/fixture
sha256sum -c studies/3751/out/fixture.sha256
mkdir -p "$base/zs-mumbling3751";tar -xzf studies/3751/out/native-fixture.tar.gz -C "$base/zs-mumbling3751"
python studies/3754/producer.py "$base" > "$w/v4.json";cmp studies/3754/out/producer.json "$w/v4.json"
cp /tmp/zs-base235/zeros3.go "$w/src/zeros3.go"
cp owner_helpers1467_test.go "$w/src/owner_helpers_test.go"
cp studies/3745/regression_test.go "$w/src/puffer_test.go";cp studies/3747/regression_test.go "$w/src/wal_test.go"
python studies/3763/assemble.py /tmp/zs-resume "$w/src/mumbling_test.go" > "$w/assembly.txt"
cmp "$w/assembly.txt" "$out/assembly.txt";cmp "$w/src/mumbling_test.go" "$out/combined-test.go.txt"
sha256sum /tmp/zs-base235/zeros3.go owner_helpers1467_test.go studies/3745/regression_test.go studies/3747/regression_test.go studies/3752/regression_test.go studies/3755/regression_test.go studies/3759/regression_test.go "$out/combined-test.go.txt" > "$out/inputs.sha256"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$w/run"
cd "$w/src";go version > "$out/go-version.txt";status=0;start=$(date +%s)
go test -c -o "$w/test" *.go >"$out/build.txt" 2>&1 || status=$?
printf '%s\n' "$status" >"$out/build.exit";printf '%s\n' "$(( $(date +%s)-start ))" >"$out/build-seconds.txt"
if test "$status" != 0;then printf '%s\n' "$status" >"$out/qualification.exit";exit "$status";fi
sha256sum "$w/test"|cut -d' ' -f1 >"$out/test-binary.sha256"
overall=0
for pair in '3745:^TestBacklogNativePufferIndexSnapshots3745$' '3747:^TestBacklogNativeSQLiteWALForkCapture3747$' '3752:^TestBacklogNativeMumbling3752$' '3755:^TestBacklogNativeV4ManifestBitmap3755$' '3759:^TestBacklogNativeSequentialManifest3759$';do
 n=${pair%%:*};regex=${pair#*:};o="/tmp/zs-resume/studies/$n/out"
 cp "$out/build.txt" "$out/build.exit" "$out/go-version.txt" "$out/inputs.sha256" "$out/test-binary.sha256" "$o/"
 printf '%s\n' "$regex" > "$o/individual-selection.txt"
 status=0;GOGC=90 "$w/test" -test.run "$regex" -test.v -test.timeout=15m >"$o/panel.txt" 2>&1||status=$?
 if test "$status" = 0 && { ! grep -q '^=== RUN ' "$o/panel.txt" || ! grep -q '^--- PASS: ' "$o/panel.txt"; };then status=125;fi
 printf '%s\n' "$status" > "$o/panel.exit";cmp /tmp/zs-base235/zeros3.go zeros3.go;printf '%s\n' "$status" > "$o/qualification.exit"
 if test "$status" != 0;then overall=1;fi
done
printf '%s\n' "$overall" >"$out/qualification.exit";exit "$overall"
