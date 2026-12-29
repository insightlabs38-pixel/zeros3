#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4001/out/qualification.exit || exit 0
test "$(cat studies/3983/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/series4001.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/wheels"
python - "$w/wheels" "$base/zs-history3972-wheels" <<'PY'
import json,sys,urllib.request,pathlib,hashlib
root,cache=map(pathlib.Path,sys.argv[1:])
for x in json.load(open("studies/3975/out/vendor.json")):
 p=root/x["file"];q=cache/x["file"]
 b=q.read_bytes() if q.is_file() else urllib.request.urlopen(x["url"],timeout=60).read()
 assert len(b)==x["bytes"] and hashlib.sha256(b).hexdigest()==x["sha256"];p.write_bytes(b)
PY
export ZS3976_WHEELS="$w/wheels"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3983/out/candidate.patch)
blob=5acc0ce11e73e78dbde914347d1a914236135b31
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4001/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4001/native.patch)" = 9b3b751e1f626bc0a8b1f9a18b36aecc4712d835
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4001 '^TestBacklogNativeHeldRootsCLI(4001|Helper4001)$' producer_guard235_test.go owner_helpers1467_test.go studies/4001/out
