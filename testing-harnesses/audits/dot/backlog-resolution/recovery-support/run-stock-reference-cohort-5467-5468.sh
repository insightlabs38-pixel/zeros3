#!/usr/bin/env bash
# Compile two test-only references sharing the exact stock owner once.
# Each executes in its own process with its own focused run selector/receipt.
# Individual published runners remain canonical cold-recovery alternatives.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5467="$r/fixtures/pypi4979/events.jsonl.gz" ZS_PAGE5445_DIR=/tmp/zs-page-directory5445 ZS_PAGE5445_MANIFEST="$r/studies/5445/out/manifest.json"
mkdir -p "$GOCACHE" "$TMPDIR" studies/5467/out studies/5468/out
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/5467/out/native-reference.exit && test -f studies/5468/out/native-reference.exit;then exit 0;fi
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
for n in 5467 5468;do sha256sum -c "studies/$n/out/inputs-preflight.sha256";sha256sum -c "studies/$n/out/fixture.sha256";done
python studies/5445/produce.py >studies/5468/out/produce-replay.txt 2>&1
sha256sum -c studies/5468/out/inputs-preflight.sha256
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/reference-cohort5467.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go "$build/"
cp studies/5467/reference_test.go "$build/text5467_test.go"
cp studies/5468/reference_test.go "$build/compact5468_test.go"
cp studies/5445/reference_test.go "$build/producer5445_test.go"
set +e
(cd "$build";GOGC=90 go test -c -o "$build/reference.test" zeros3.go text5467_test.go compact5468_test.go producer5445_test.go)>studies/5467/out/cohort-build.txt 2>&1
rc=$?
set -e
printf '%s\n' "$rc" >studies/5467/out/cohort-build.exit
if test "$rc" != 0;then
 echo "Shared build failed; original isolated runners should be used" >&2
 exit "$rc"
fi
sha256sum "$build/reference.test" | sed "s|$build/reference.test|reference.test|" >studies/5467/out/cohort-binary.sha256
cp studies/5467/out/cohort-binary.sha256 studies/5468/out/cohort-binary.sha256
for spec in '5467:TestNativeTextHeldKeyReference5467' '5468:TestNativeCompactHeaderDirectory5468';do
 n=${spec%%:*};name=${spec#*:};out="studies/$n/out"
 if test -f "$out/native-reference.exit";then continue;fi
 set +e
 "$build/reference.test" -test.v -test.run "^$name$" -test.timeout=20m >"$out/native-stage.txt" 2>&1
 rc=$?
 set -e
 printf '%s\n' "$rc" >"$out/native-reference.exit"
done
