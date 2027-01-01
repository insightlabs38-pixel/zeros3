#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5304/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CDF_ROOT5293="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
# Never test an unqualified parent; the independent source is pinned exactly.
test "$(cat studies/5296/out/qualification.exit)" = 0
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
test "$(cat studies/5296/out/final-engine.txt)" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -f /tmp/zs-netcdf5298-wide/cdf5-wide-dim.nc || ! -f /tmp/zs-netcdf5298-wide/cdf2-wide-single.nc ]];then
 if [[ ! -d /tmp/zs-netcdf5292-py ]];then bash studies/5292/replay.sh;fi
 p=$(mktemp);cp studies/5298/out/wide.json "$p"
 PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5298/produce-wide.py
 cmp "$p" studies/5298/out/wide.json;rm -f "$p"
fi
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/widecdf5304.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner251/zeros3.go studies/5304/reference_test.go "$build/"
(cd "$build";patch --fuzz=0 -p1 <"$r/studies/5296/out/candidate.patch";git hash-object zeros3.go;sha256sum zeros3.go) >"$out/parent-replay.txt"
test "$(git hash-object "$build/zeros3.go")" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
printf '8ec53acb637c837c8912d84bbf81c30965de2c8bc7353c47eaf58dd8d9b46be8  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeCDFWide5304$' -timeout=15m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-stage.exit"
if [[ "$rc" != 0 ]];then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
set +e
(cd "$build";GOGC=90 go test -race -v -run '^TestNativeCDFWide5304$' -timeout=15m zeros3.go reference_test.go) >"$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/race.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
