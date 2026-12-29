#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3976/out/qualification.exit || exit 0
test "$(cat studies/3975/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/series3976.XXXXXX");trap 'rm -rf "$w"' EXIT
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
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3976 '^TestBacklogNativeReleaseSeriesRootReuse3976$' owner_helpers1467_test.go studies/3976/out
