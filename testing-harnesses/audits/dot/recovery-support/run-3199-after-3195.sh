#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3195/out/qualification.exit)" = 0
test "$(cat studies/3169/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-alpbits3199.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3163/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3169/out/candidate.patch)
blob=$(cat studies/3169/out/final-engine.txt);test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys,difflib
p=pathlib.Path('studies/3199');s=pathlib.Path(sys.argv[1]).read_text();a=s.index('func alpPackedAt(');b=s.index('func pqALPDecodeVector(',a);new=s[:a]+p.joinpath('packed.go.txt').read_text()+'\n'+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3199 '^TestBacklogNativeALP(Vector3163|VectorBatch3169|CRCMultiPage3195)$' producer_guard235_test.go owner_helpers1467_test.go studies/3199/out
