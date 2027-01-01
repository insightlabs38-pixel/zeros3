#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5306/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5306="$r" ZS_CDF_SOURCE5306=/tmp/zs-cdf5306
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
export PYTHONPATH="/tmp/zs-netcdf5292-py${PYTHONPATH:+:$PYTHONPATH}"
if [[ ! -f /tmp/zs-cdf5306/v3.nc ]];then
 p=$(mktemp);cp "$out/producer.json" "$p";python studies/5306/produce.py;cmp "$p" "$out/producer.json";rm -f "$p"
fi
python - <<'PY'
import hashlib,json,pathlib
for r in json.load(open('studies/5306/out/producer.json')):
 b=(pathlib.Path('/tmp/zs-cdf5306')/r['name']).read_bytes();assert len(b)==r['bytes'] and hashlib.sha256(b).hexdigest()==r['sha256']
PY
if [[ ! -f "$out/plan.json" ]];then gzip -dc "$out/plan.json.gz" >"$out/plan.json";fi
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/cdfcompose5306.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_OUTPUT5306="$build/output";mkdir "$ZS_OUTPUT5306"
cp owner251/zeros3.go studies/5306/reference_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestCDFRecordComposeActual5306$' -timeout=15m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-stage.exit";if [[ "$rc" != 0 ]];then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
cp "$ZS_OUTPUT5306/native.json" "$out/native.json"
set +e
python studies/5306/verify.py "$ZS_OUTPUT5306" >"$out/external.json" 2>"$out/external-error.txt"
rc=$?;set -e;echo "$rc" >"$out/external.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
