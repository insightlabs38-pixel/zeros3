#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5355/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CDF_ROOT5293="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(cat studies/5296/out/qualification.exit)" = 0
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
mkdir -p owner5296
if [[ ! -f owner5296/zeros3.go ]];then cp owner251/zeros3.go owner5296/zeros3.go;(cd owner5296;patch --fuzz=0 -p1 <"$r/studies/5296/out/candidate.patch");fi
test "$(git hash-object owner5296/zeros3.go)" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
if [[ ! -f /tmp/zs-time5348/calendar-controls.nc ]];then
 p=$(mktemp -d);cp studies/5348/out/{producer.json,time-oracle.json} "$p/";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5348/time.py;cmp "$p/producer.json" studies/5348/out/producer.json;cmp "$p/time-oracle.json" studies/5348/out/time-oracle.json;rm -rf "$p"
fi
python - <<'PY'
import hashlib,json,pathlib
d=json.load(open('studies/5348/out/producer.json'));b=(pathlib.Path('/tmp/zs-time5348')/d['file']).read_bytes();assert len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256']
PY
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/cdfcalendar5355.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner5296/zeros3.go studies/5355/{reference_test.go,calendar_test.go,numeric_test.go,utc_test.go} "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeUTCReference5355$' -timeout=15m zeros3.go reference_test.go calendar_test.go numeric_test.go utc_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
