#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5312/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_DIST_ROOT5311="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
if [[ ! -f owner255/zeros3.go ]];then mkdir -p owner255;curl -fsSL --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/f8d58d95c803363251259869a1a9f7b46f3cb175/zeros3.go -o owner255/zeros3.go;fi
test "$(git hash-object owner255/zeros3.go)" = 462a6a2a1081b2d4a6efb59c471ce350b54cba07
printf '68e7f5627bd82a19cd3b9a24d139a034b066076ed5f5d1816d847aa5ab9584f1  owner255/zeros3.go\n'|sha256sum -c -
tool=/tmp/zs-go1275
if [[ ! -x "$tool/go/bin/go" ]];then
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336;tar -xzf "$z" -C "$tool";rm -f "$z";trap - EXIT
fi
export PATH="$tool/go/bin:$PATH";test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -f studies/5311/out/oracle.json ]];then gzip -dc studies/5311/out/oracle.json.gz >studies/5311/out/oracle.json;fi
if [[ ! -f /tmp/zs-vector-dist5311/weather-shift.f32 ]];then
 if [[ ! -d /tmp/zs-netcdf5292-py || ! -f /tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc ]];then bash studies/5292/replay.sh;fi
 if [[ ! -f /tmp/zs-fashion5308/t10k-images-idx3-ubyte.gz ]];then python studies/5308/acquire.py;fi
 p=$(mktemp);cp studies/5311/out/oracle.json "$p"
 OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1 PYTHONPATH=/tmp/zs-netcdf5292-py python studies/5311/oracle.py >"$out/fixture-recovery.txt"
 cmp "$p" studies/5311/out/oracle.json;rm -f "$p"
fi
python - <<'PY'
import json,pathlib,hashlib
for r in json.load(open('studies/5311/out/oracle.json'))['fixtures']:
 b=(pathlib.Path('/tmp/zs-vector-dist5311')/r['name']).read_bytes()
 assert len(b)==r['rows']*r['dim']*4 and hashlib.sha256(b).hexdigest()==r['sha256']
print('actual fixture bytes/sha exact')
PY
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner255/zeros3.go 462a6a2a1081b2d4a6efb59c471ce350b54cba07 studies/5312 '^TestVectorDistribution(Native|CLIHelper)5312$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
