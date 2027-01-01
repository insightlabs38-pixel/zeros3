#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5280/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT_CIFTI5280="$r" ZS_CIFTI_BASE5280=/tmp/zs-native-cifti5280-base ZS_CIFTI_INTENTS5280=/tmp/zs-native-cifti5280-intents ZS_CIFTI_SCALE5280=/tmp/zs-native-cifti5280-scale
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
for pair in "5269:$ZS_CIFTI_BASE5280" "5271:$ZS_CIFTI_INTENTS5280" "5279:$ZS_CIFTI_SCALE5280";do
 study=${pair%%:*};dir=${pair#*:};if [[ -d "$dir" ]];then dir=$(mktemp -d /tmp/cifti5280.XXXXXX);rmdir "$dir";fi
 python "studies/$study/restore.py" "$dir"
 case "$study" in 5269) export ZS_CIFTI_BASE5280="$dir";;5271) export ZS_CIFTI_INTENTS5280="$dir";;5279) export ZS_CIFTI_SCALE5280="$dir";;esac
done >"$out/fixture-restore.txt"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
test "$(cat studies/5267/out/qualification.exit)" = 0
mkdir -p owner5267
if [[ ! -f owner5267/zeros3.go ]];then cp owner251/zeros3.go owner5267/zeros3.go;(cd owner5267;patch --fuzz=0 -p1 < "$r/studies/5267/out/candidate.patch") >"$out/parent-apply.txt";fi
test "$(git hash-object owner5267/zeros3.go)" = c0b7e504d51198c3909ea101dbd76773dd38beef
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner5267/zeros3.go c0b7e504d51198c3909ea101dbd76773dd38beef studies/5280 '^TestCifti(Native|CLIHelper)5280$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
