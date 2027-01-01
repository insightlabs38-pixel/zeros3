#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5204/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5204="$r" ZS_OLD_GO5204="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src" ZS_NEW_GO5204="/tmp/zs-go1275/go/src"
mkdir -p "$GOCACHE" "$TMPDIR" "$out"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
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
go version >"$out/go-version.txt"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
w=$(mktemp -d "$TMPDIR/catalogcarrier5204.XXXXXX");trap 'rm -rf -- "$w"' EXIT
cp owner251/zeros3.go owner_helpers1467_test.go studies/5204/reference_test.go "$w/"

set +e
(cd "$w";go test -v -timeout 30m -run '^TestNativeContentCommitment5204$' *.go) >"$out/native-reference.txt" 2>"$out/native-reference-error.txt"
rc=$?;echo "$rc" >"$out/native-stage.exit";if test "$rc" != 0;then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
w2=$(mktemp -d "$TMPDIR/sidecar5204.XXXXXX");trap 'rm -rf -- "$w" "$w2"' EXIT
cp studies/5015/sidecar.go studies/5204/sidecar_test.go "$w2/"
export ZS_RECEIPT5204="$r/$out/native-receipts.jsonl"
set +e;(cd "$w2";go test -v -run '^TestNativeReceiptsSidecar5204$' *.go) >"$out/external.txt" 2>"$out/external-error.txt";rc=$?;set -e;echo "$rc" >"$out/external.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
