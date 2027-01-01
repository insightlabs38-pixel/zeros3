#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5343/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner255/zeros3.go)" = 462a6a2a1081b2d4a6efb59c471ce350b54cba07
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
bash studies/5343/acquire.sh >"$out/reacquire.txt" 2>&1
export ZS_MNIST5343=/tmp/zs-mnist5343 ZS_OWNER5343="$r/owner255/zeros3.go" ZS_OUT5343="$r/$out"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/cut-holdout5343.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_PHOTO5343="$build/photo-r0.nii"
python - <<'PY'
import json,pathlib,hashlib,zipfile,os
z=json.load(open('studies/5343/out/source.json'))
for d in z['files']:
 b=(pathlib.Path('/tmp/zs-mnist5343')/d['name']).read_bytes();assert len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256']
p=pathlib.Path('studies/5286/out');m=json.load(open(p/'photo-manifest.json'));assert hashlib.sha256((p/'photo-revisions.zip').read_bytes()).hexdigest()==m['archive_sha256']
with zipfile.ZipFile(p/'photo-revisions.zip')as zf:
 d=m['files'][0];b=zf.read(d['label']);assert d['offset']==544 and len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256'];pathlib.Path(os.environ['ZS_PHOTO5343']).write_bytes(b)
PY
cp owner255/zeros3.go studies/5343/reference_test.go studies/5343/kernels_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeCutHoldout5343$' -timeout=15m zeros3.go reference_test.go kernels_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
