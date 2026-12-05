#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
home="$PWD"
base="$home/tmp/early"
export GOMAXPROCS=1
mkdir -p tmp/cli
caseDir="$home/tmp/cli"
candidate="${LR50_CANDIDATE:-selected}"
prefix="${LR50_LOG_PREFIX:-}"
timeLog="raw/${prefix}cli-time.tsv"
reportLog="raw/${prefix}cli-reports.jsonl"
for v in stock "$candidate"; do
 (cd "tmp/$v";go build -trimpath -o zeros3 zeros3.go;go vet zeros3.go) > "raw/build-vet-$v.txt" 2>&1
done
cp "$base/auth0.pack" "$caseDir/damaged"
python3 - "$caseDir/damaged" <<'PY'
import sys
with open(sys.argv[1],'r+b') as f:
 f.seek(3*1024*1024+127); b=f.read(1); f.seek(-1,1); f.write(bytes([b[0]^64]))
PY
rm -f "$caseDir"/out-* "$caseDir"/side-*
: >"$timeLog"
: >"$reportLog"
for rep in 1 2 3 4 5; do
 if [ "$((rep%2))" = 0 ];then order="$candidate stock";else order="stock $candidate";fi
 for v in $order; do
  bin="$home/tmp/$v/zeros3"
  suffix="$rep-$v"
  python3 code/measure.py "$timeLog" create "$suffix" taskset -c "${LR50_CPU:-8}" "$bin" pack-parity create -pack "$base/auth0.pack" -sidecar "$caseDir/side-$suffix" >>"$reportLog"
  cmp "$caseDir/side-$suffix" "$base/auth0.pack.parity";rm "$caseDir/side-$suffix"
  python3 code/measure.py "$timeLog" restore "$suffix" taskset -c "${LR50_CPU:-8}" "$bin" pack-parity restore -pack "$caseDir/damaged" -sidecar "$base/auth0.pack.parity" -out "$caseDir/out-$suffix" >>"$reportLog"
  cmp "$caseDir/out-$suffix" "$base/auth0.pack";rm "$caseDir/out-$suffix"
 done
done
