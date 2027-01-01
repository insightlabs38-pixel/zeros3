#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5354/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CDF_ROOT5293="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5296/out/qualification.exit)" = 0
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
mkdir -p owner5296
if [[ ! -f owner5296/zeros3.go ]];then cp owner251/zeros3.go owner5296/zeros3.go;(cd owner5296;patch --fuzz=0 -p1 <"$r/studies/5296/out/candidate.patch");fi
test "$(git hash-object owner5296/zeros3.go)" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
if [[ ! -f /tmp/zs-cdf5346/NETCDF3_CLASSIC.nc ]];then
 p=$(mktemp);cp studies/5346/out/producer.json "$p";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5346/produce.py;cmp "$p" studies/5346/out/producer.json;rm -f "$p"
fi
python - <<'PY'
import hashlib,json,pathlib
for d in json.load(open('studies/5346/out/producer.json')):
 b=(pathlib.Path('/tmp/zs-cdf5346')/d['name']).read_bytes();assert len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256']
PY
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner5296/zeros3.go f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921 studies/5354 '^TestClassicNumeric(Native|PinBudget)5354$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
