#!/usr/bin/env bash
# Reuse only the compilation of unchanged DF235 for two independent reference
# panels. There is no combined engine change, candidate patch, race or integration gate.
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3741/out/qualification.exit;then exit 0;fi
# Leave single-reference recovery available if either panel has already run.
for n in 3734 3736;do if test -f studies/$n/out/qualification.exit;then exit 0;fi;done
out=/tmp/zs-resume/studies/3741/out
w=$(mktemp -d "$TMPDIR/refs3741.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/src" "$w/run"
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3654/producer.py "$base" >"$w/producer3654.json";cmp studies/3654/out/producer.json "$w/producer3654.json"
python studies/3649/producer.py "$base" >"$w/producer3649.json";cmp studies/3649/out/producers.json "$w/producer3649.json"
cp /tmp/zs-base235/zeros3.go "$w/src/zeros3.go"
cp owner_helpers1467_test.go "$w/src/owner_helpers_test.go"
cp studies/3734/regression_test.go "$w/src/period3734_test.go"
cp studies/3736/regression_test.go "$w/src/legacy3736_test.go"
sha256sum /tmp/zs-base235/zeros3.go owner_helpers1467_test.go studies/3734/regression_test.go studies/3736/regression_test.go >"$out/inputs.sha256"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$w/run"
cd "$w/src";go version >"$out/go-version.txt"
status=0;start=$(date +%s)
go test -c -o "$w/test" *.go >"$out/build.txt" 2>&1 || status=$?
printf '%s\n' "$status" >"$out/build.exit";printf '%s\n' "$(( $(date +%s)-start ))" >"$out/build-seconds.txt"
if test "$status" != 0;then
 # Do not mark either individual reference failed solely from a shared
 # compilation conflict. The existing individual runner remains available.
 printf '%s\n' "$status" >"$out/qualification.exit";exit "$status"
fi
sha256sum "$w/test" | cut -d' ' -f1 >"$out/test-binary.sha256"
overall=0
for pair in '3734:^TestBacklogNativePeriodicArchiveSummary3734$' '3736:^TestBacklogLegacyRepeatArchiveFixture3736$';do
 n=${pair%%:*};regex=${pair#*:};o="/tmp/zs-resume/studies/$n/out"
 cp "$out/build.txt" "$out/build.exit" "$out/go-version.txt" "$out/inputs.sha256" "$out/test-binary.sha256" "$o/"
 printf '%s\n' "$regex" >"$o/individual-selection.txt"
 status=0
 GOGC=90 "$w/test" -test.run "$regex" -test.v -test.timeout=15m >"$o/panel.txt" 2>&1 || status=$?
 if test "$status" = 0 && { ! grep -q '^=== RUN ' "$o/panel.txt" || ! grep -q '^--- PASS: ' "$o/panel.txt"; };then status=125;fi
 printf '%s\n' "$status" >"$o/panel.exit"
 cmp /tmp/zs-base235/zeros3.go zeros3.go
 printf '%s\n' "$status" >"$o/qualification.exit"
 if test "$status" != 0;then overall=1;fi
done
printf '%s\n' "$overall" >"$out/qualification.exit";exit "$overall"
