#!/usr/bin/env bash
# Identical stock DF263 compiler cohort; separate processes and focused receipts.
# Canonical isolated runners stay available after confirmed session loss.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CAIDA_DIR5485=/tmp/zs-caida5484/windows ZS_CAIDA_WINDOWS5485="$r/studies/5484/out/windows.json" ZS_EPINIONS5483=/tmp/zs-graph5483/soc-Epinions1.txt.gz
mkdir -p "$GOCACHE" "$TMPDIR" studies/5497/out studies/5499/out
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/5497/out/native-reference.exit && test -f studies/5499/out/native-reference.exit;then exit 0;fi
test "$(git hash-object owner263/zeros3.go)" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  owner263/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
for n in 5497 5499;do sha256sum -c "studies/$n/out/inputs-preflight.sha256";sha256sum -c "studies/$n/out/fixture.sha256";done
python studies/5485/produce.py > studies/5497/out/producer-replay.txt 2>&1
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/reference-cohort5497.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go "$build/"
cp studies/5497/reference_test.go "$build/temporal5497_test.go"
cp studies/5499/reference_test.go "$build/cold5499_test.go"
set +e
(cd "$build";GOGC=90 go test -c -o "$build/reference.test" zeros3.go temporal5497_test.go cold5499_test.go)>studies/5497/out/cohort-build.txt 2>&1
rc=$?;set -e
printf '%s\n' "$rc" >studies/5497/out/cohort-build.exit
if test "$rc" != 0;then echo "Shared build failed; use original isolated runner" >&2;exit "$rc";fi
sha256sum "$build/reference.test" | sed "s|$build/reference.test|reference.test|" >studies/5497/out/cohort-binary.sha256
cp studies/5497/out/cohort-binary.sha256 studies/5499/out/cohort-binary.sha256
for spec in '5497:TestNativeCompactTemporalIntervals5497' '5499:TestNativeColdPointMembership5499';do
 n=${spec%%:*};name=${spec#*:};out="studies/$n/out"
 if test -f "$out/native-reference.exit";then continue;fi
 set +e;GOGC=90 "$build/reference.test" -test.v -test.run "^$name$" -test.timeout=20m >"$out/native-stage.txt" 2>&1
 rc=$?;set -e;printf '%s\n' "$rc" >"$out/native-reference.exit"
done
