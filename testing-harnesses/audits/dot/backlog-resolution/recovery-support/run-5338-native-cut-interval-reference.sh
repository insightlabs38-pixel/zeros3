#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5338/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner255/zeros3.go)" = 462a6a2a1081b2d4a6efb59c471ce350b54cba07
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ ! -f /tmp/zs-siftsmall5313.tgz ]];then curl -fLsS --retry 2 --max-time 120 https://github.com/TileDB-Inc/TileDB-Vector-Search/releases/download/0.0.1/siftsmall.tgz -o /tmp/zs-siftsmall5313.tgz;fi
sha256sum -c studies/5313/out/source.sha256
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/vkernel5338.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_SIFT5315="$build/source" ZS_OUT5338="$r/$out";mkdir "$ZS_SIFT5315"
python - "$ZS_SIFT5315" <<'PY'
import pathlib,tarfile,sys
p=pathlib.Path(sys.argv[1])
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 for n in ('siftsmall_base.fvecs','siftsmall_query.fvecs'):
  (p/n).write_bytes(z.extractfile(n).read())
PY
export ZS_FASHION5338=/tmp/zs-fashion5308
mkdir -p "$ZS_FASHION5338"
python - <<'PYFASHION'
import os,json,pathlib,hashlib,urllib.request
q=pathlib.Path(os.environ['ZS_FASHION5338']);z=json.load(open('studies/5308/out/sources.json'))
for f in z['files']:
 p=q/f['name']
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://raw.githubusercontent.com/'+z['repo']+'/'+z['commit']+'/data/fashion/'+f['name'],timeout=90).read())
 b=p.read_bytes();assert len(b)==f['bytes'] and hashlib.sha256(b).hexdigest()==f['sha256']
PYFASHION
cp owner255/zeros3.go studies/5338/reference_test.go studies/5338/fvec_helper_test.go studies/5338/kernels_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeCutInterval5338$' -timeout=15m zeros3.go reference_test.go fvec_helper_test.go kernels_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
