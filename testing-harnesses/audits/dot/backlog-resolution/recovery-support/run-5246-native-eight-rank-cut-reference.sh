#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5246/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CUT5246=/tmp/zs-cut5246-source ZS_DUMP5246=/tmp/zs-cut5246-native-export
mkdir -p "$GOCACHE" "$TMPDIR" "$out"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(cat studies/5231/out/qualification.exit)" = 0
# Exact immutable owner. Recover only a missing local owner, never overwrite different bytes.
if [[ ! -f owner251/zeros3.go ]]; then
 mkdir -p owner251
 python - <<'PY'
import urllib.request,hashlib,pathlib
u='https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/7498f738db0ae013e84d3e32864b54b44660912d/zeros3.go'
b=urllib.request.urlopen(u,timeout=60).read()
assert hashlib.sha256(b).hexdigest()=='fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4'
assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='c6317f4abacfed766782500b29789913bf1ebf07'
pathlib.Path('owner251/zeros3.go').write_bytes(b)
PY
fi
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
tool=/tmp/zs-go1275
if [[ ! -x "$tool/go/bin/go" ]];then
 mkdir -p "$tool"
 z=$(mktemp /tmp/go1275.XXXXXX.tar.gz)
 trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336
 tar -xzf "$z" -C "$tool"
 rm -f "$z"
 trap - EXIT
fi
export PATH="$tool/go/bin:$PATH"
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs.sha256"
python studies/5246/restore.py "$ZS_CUT5246" >"$out/fixture-restore.json"
go version >"$out/go-version.txt"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/native-cut5246.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner251/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 < "$r/studies/5231/out/candidate.patch") >"$out/apply.txt"
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/5231/out/final-engine.txt)"
git hash-object "$w/zeros3.go" >"$out/parent-engine.txt";sha256sum "$w/zeros3.go" >>"$out/parent-engine.txt"
cp owner_helpers1467_test.go studies/5246/reference_test.go "$w/"
set +e
(cd "$w";go test -v -timeout 20m -run '^TestActualEightRankCut5246$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" >"$out/native-stage.exit";set -e
if [[ "$rc" != 0 ]];then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
export PYTHONPATH="/tmp/zs-safetensors5230${PYTHONPATH:+:$PYTHONPATH}" OPENBLAS_NUM_THREADS=1 OMP_NUM_THREADS=1
if ! python -c 'import safetensors;assert safetensors.__version__=="0.7.0"';then python -m pip install --no-cache-dir --no-deps --target /tmp/zs-safetensors5230 safetensors==0.7.0;fi
python -c 'import numpy,sklearn,safetensors;assert numpy.__version__=="2.3.5" and sklearn.__version__=="1.8.0" and safetensors.__version__=="0.7.0"'
set +e
python studies/5233/verify.py "$ZS_DUMP5246" >"$out/external.json" 2>"$out/external-error.txt";rc=$?;set -e;echo "$rc" >"$out/external.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
