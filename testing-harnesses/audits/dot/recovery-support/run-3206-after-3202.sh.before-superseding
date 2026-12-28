#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3202/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-geosem3206.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3153/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3156/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3172/out/candidate.patch)
blob=$(cat studies/3172/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys,difflib
p=pathlib.Path('studies/3206');s=pathlib.Path(sys.argv[1]).read_text();a=s.index('// Pre-walk actual page headers and charge two complete analyzer passes.');b=s.index('q := ParquetVerifiedGeometryGroup',a)
new=s[:a]+s[b:]
a=new.index('a := repPQNewAnalyzer(rd, p, lim)',new.index('func (s *Store) FileTreeVerifyParquetGeometry'));b=new.index('if spec.MaxDef == 0',a)
new=new[:a]+'''if e := parquetGeoSemanticContent(rd,p,c,lim.norm(),&pages,&decoded,val,lv); e != nil { return fail(e) }
        '''+new[b:]
new=new.replace('DecodedPageWork charges actual declared uncompressed page bodies for both\n// native analyzer passes, not temporary allocation or CPU cycles.','DecodedPageWork charges actual declared uncompressed page bodies once,\n// not temporary allocation or CPU cycles.')
new+='\n'+p.joinpath('semantic.go.txt').read_text()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3206 '^TestBacklogNative(ParquetVerifiedGeometry3156|VerifiedGeometryIndex3172|GeometrySemantic3206)$' producer_guard235_test.go owner_helpers1467_test.go studies/3206/out
