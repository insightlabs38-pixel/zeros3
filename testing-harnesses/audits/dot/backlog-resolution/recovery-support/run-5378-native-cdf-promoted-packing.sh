#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5378/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CDF_ROOT5293="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5354/out/qualification.exit)" = 0
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
mkdir -p owner5296 owner5354
if [[ ! -f owner5296/zeros3.go ]];then cp owner251/zeros3.go owner5296/zeros3.go;(cd owner5296;patch --fuzz=0 -p1 <"$r/studies/5296/out/candidate.patch");fi
test "$(git hash-object owner5296/zeros3.go)" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
if [[ ! -f owner5354/zeros3.go ]];then cp owner5296/zeros3.go owner5354/zeros3.go;(cd owner5354;patch --fuzz=0 -p1 <"$r/studies/5354/out/candidate.patch");fi
test "$(git hash-object owner5354/zeros3.go)" = 0fb09bbbfa8d37fe76b2f252ef6cc0f2309b37b0
printf '944ae67ef0e49de1a802dfa7b7b1e53654dedfbbbed5e64c652f2465c1927347  owner5354/zeros3.go\n' | sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
if [[ ! -f /tmp/zs-cdf5346/NETCDF3_CLASSIC.nc ]];then
 p=$(mktemp);cp studies/5346/out/producer.json "$p";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5346/produce.py;cmp "$p" studies/5346/out/producer.json;rm -f "$p"
fi
if [[ ! -f /tmp/zs-cdf5361/lattice.nc ]];then
 p=$(mktemp -d);cp studies/5362/out/{producer.json,lattice.json} "$p";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5362/lattice.py;cmp "$p/producer.json" studies/5362/out/producer.json;cmp "$p/lattice.json" studies/5362/out/lattice.json;rm -rf "$p"
fi
python - <<'PY'
import hashlib,json,pathlib
d=json.load(open('studies/5362/out/producer.json'));b=(pathlib.Path('/tmp/zs-cdf5361')/d['name']).read_bytes();assert len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256']
for d in json.load(open('studies/5346/out/producer.json')):
 b=(pathlib.Path('/tmp/zs-cdf5346')/d['name']).read_bytes();assert len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256']
PY
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner5354/zeros3.go 0fb09bbbfa8d37fe76b2f252ef6cc0f2309b37b0 studies/5378 '^TestCDFPromotedPacking5378$|^TestClassicNumeric(Native|PinBudget)5354$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
