#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5316/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CDF_ROOT5293="$r" ZS_CDF_NATIVE5296=/tmp/zs-native-cdf5296
mkdir -p "$GOCACHE" "$TMPDIR" "$out"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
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
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336;tar -xzf "$z" -C "$tool";rm -f "$z";trap - EXIT
fi
export PATH="$tool/go/bin:$PATH"
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
test "$(cat studies/5296/out/qualification.exit)" = 0
mkdir -p owner5296
if [[ ! -f owner5296/zeros3.go ]];then cp owner251/zeros3.go owner5296/zeros3.go;(cd owner5296;patch --fuzz=0 -p1 <"$r/studies/5296/out/candidate.patch");fi
test "$(git hash-object owner5296/zeros3.go)" = f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921
printf "8ec53acb637c837c8912d84bbf81c30965de2c8bc7353c47eaf58dd8d9b46be8  owner5296/zeros3.go\n"|sha256sum -c -
if [[ -d "$ZS_CDF_NATIVE5296" ]];then ZS_CDF_NATIVE5296=$(mktemp -d /tmp/cdf5296.XXXXXX);rmdir "$ZS_CDF_NATIVE5296";export ZS_CDF_NATIVE5296;fi
if ! python studies/5296/restore.py "$ZS_CDF_NATIVE5296" >"$out/fixture-restore.txt" 2>&1;then
 ZS_CDF_NATIVE5296=$(mktemp -d /tmp/cdf5296.XXXXXX);rmdir "$ZS_CDF_NATIVE5296";export ZS_CDF_NATIVE5296
 bash studies/5292/replay.sh >"$out/source-recovery.txt" 2>&1
 python studies/5296/restore.py "$ZS_CDF_NATIVE5296" >"$out/fixture-restore.txt"
fi
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner5296/zeros3.go f48f7ee9f2b6729ad6eaf8e86ce0b276f3f40921 studies/5316 '^TestClassicCDF(Native5296|CLIHelper5296|FusedNative5316)$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
