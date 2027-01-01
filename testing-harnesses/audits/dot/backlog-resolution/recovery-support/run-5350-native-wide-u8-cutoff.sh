#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5350/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(git hash-object owner255/zeros3.go)" = 462a6a2a1081b2d4a6efb59c471ce350b54cba07
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
bash studies/5343/acquire.sh >"$out/reacquire.txt" 2>&1
export ZS_MNIST5343=/tmp/zs-mnist5343 ZS_OWNER5343="$r/owner255/zeros3.go" ZS_OUT5350="$r/$out"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/wide-u85350.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_PHOTO5343="$build/photo-r0.nii" ZS_SIFT5315="$build/sift"
mkdir "$ZS_SIFT5315"
if [[ ! -f /tmp/zs-siftsmall5313.tgz ]];then curl -fLsS --retry 2 --max-time 120 https://github.com/TileDB-Inc/TileDB-Vector-Search/releases/download/0.0.1/siftsmall.tgz -o /tmp/zs-siftsmall5313.tgz;fi
sha256sum -c studies/5313/out/source.sha256
python - <<'PY'
import json,pathlib,hashlib,zipfile,os,tarfile
z=json.load(open('studies/5343/out/source.json'))
for d in z['files']:
 b=(pathlib.Path('/tmp/zs-mnist5343')/d['name']).read_bytes();assert len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256']
p=pathlib.Path('studies/5286/out');m=json.load(open(p/'photo-manifest.json'));assert hashlib.sha256((p/'photo-revisions.zip').read_bytes()).hexdigest()==m['archive_sha256']
with zipfile.ZipFile(p/'photo-revisions.zip')as zf:
 d=m['files'][0];b=zf.read(d['label']);assert d['offset']==544 and len(b)==d['bytes'] and hashlib.sha256(b).hexdigest()==d['sha256'];pathlib.Path(os.environ['ZS_PHOTO5343']).write_bytes(b)
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz')as f:
 for n in ('siftsmall_base.fvecs','siftsmall_query.fvecs'):(pathlib.Path(os.environ['ZS_SIFT5315'])/n).write_bytes(f.extractfile(n).read())
PY
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner255/zeros3.go 462a6a2a1081b2d4a6efb59c471ce350b54cba07 studies/5350 '^TestNativeWide(U8Cut|Typed)5350$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
