#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
test "$(cat studies/3156/out/qualification.exit)" = 0
work=$(mktemp -d /tmp/zs-geoindex3172.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3153/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3156/out/candidate.patch)
blob=$(cat studies/3156/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys,difflib
p=pathlib.Path('studies/3172');s=pathlib.Path(sys.argv[1]).read_text()
a=s.index('type ParquetVerifiedGeometryGroup struct');b=s.index('type ParquetGeometryVerificationInfo struct',a)
g=s[a:b];assert 'Rows, NonNull, Nulls, Empty' in g
g=g.replace('Rows, NonNull, Nulls, Empty','Rows, NonNull, Nulls, Empty, UnknownXY')
new=s[:a]+g+s[b:]
assert new.count('q.Empty++')>=1
a=new.index('q.Empty++',new.index('func (s *Store) FileTreeVerifyParquetGeometry'))
b=new.index('}',a)
new=new[:b+1]+' else if w.box.mask&3 != 3 { q.UnknownXY++ }'+new[b+1:]
new+='\n'+p.joinpath('syntax.go.txt').read_text().split('package main\n',1)[1].lstrip()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3172 '^TestBacklogNative(ParquetVerifiedGeometry3156|VerifiedGeometryIndex3172)$' producer_guard235_test.go owner_helpers1467_test.go studies/3172/out
