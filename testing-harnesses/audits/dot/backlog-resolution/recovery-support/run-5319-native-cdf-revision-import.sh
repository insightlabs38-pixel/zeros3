#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5319/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CDF_ROOT5293="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5296/out/qualification.exit)" = 0
if [[ ! -f owner251/zeros3.go ]];then mkdir -p owner251;curl -fsSL --retry 2 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/7498f738db0ae013e84d3e32864b54b44660912d/zeros3.go -o owner251/zeros3.go;fi
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
mkdir -p owner5296
if [[ ! -f owner5296/zeros3.go ]];then cp owner251/zeros3.go owner5296/zeros3.go;(cd owner5296;patch --fuzz=0 -p1 <"$r/studies/5296/out/candidate.patch");fi
test "$(git hash-object owner5296/zeros3.go)" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
printf '8ec53acb637c837c8912d84bbf81c30965de2c8bc7353c47eaf58dd8d9b46be8  owner5296/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -f /tmp/zs-cdf5306/v3.nc ]];then
 if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
 p=$(mktemp);cp studies/5306/out/producer.json "$p";PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5306/produce.py;cmp "$p" studies/5306/out/producer.json;rm -f "$p"
fi
if [[ ! -f studies/5306/out/plan.json ]];then gzip -dc studies/5306/out/plan.json.gz >studies/5306/out/plan.json;fi
python - <<'PY'
import hashlib,json,pathlib
for r in json.load(open('studies/5306/out/producer.json')):
 b=(pathlib.Path('/tmp/zs-cdf5306')/r['name']).read_bytes();assert len(b)==r['bytes'] and hashlib.sha256(b).hexdigest()==r['sha256']
PY
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner5296/zeros3.go f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921 studies/5319 '^TestCDFRevisionNative5319$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
