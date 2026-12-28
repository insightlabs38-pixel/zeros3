#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
test "$(cat studies/3156/out/qualification.exit)" = 0
work=$(mktemp -d /tmp/zs-geometry3171.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3153/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3156/out/candidate.patch)
blob=$(cat studies/3156/out/final-engine.txt)
test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys,difflib
p=pathlib.Path('studies/3171');s=pathlib.Path(sys.argv[1]).read_text()
a=s.index('type parquetGeoEnvelope struct');b=s.index('// ParquetGeometryVerificationLimits bounds',a)
new=s[:a]+p.joinpath('syntax.go.txt').read_text().split('package main\n',1)[1].lstrip()+'\n'+s[b:]
new=new.replace('The initial verified profile is flat required/optional WKB point/line/polygon.','The verified profile is flat required/optional ISO WKB planar geometry types 1–7.')
assert new.count('unsupported verified WKB profile')==1
j=new.index('unsupported verified WKB profile');a=new.rfind('code%1000',0,j);assert new[a:a+13]=='code%1000 > 3'
new=new[:a]+new[a:].replace('code%1000 > 3','code%1000 > 7',1)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3171 '^TestBacklogNativeParquet(VerifiedGeometry3156|NestedGeometry3171)$' producer_guard235_test.go owner_helpers1467_test.go studies/3171/out
