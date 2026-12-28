#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
test "$(cat studies/3163/out/qualification.exit)" = 0
base=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
work=$(mktemp -d /tmp/zs-alp3169.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp "$base" "$work/zeros3.go"
(cd "$work";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3163/out/candidate.patch)
blob=$(cat studies/3163/out/final-engine.txt)
test "$(git hash-object "$work/zeros3.go")" = "$blob"
python - "$work/zeros3.go" <<'PY'
import pathlib,sys,difflib
p=pathlib.Path('studies/3169');s=pathlib.Path(sys.argv[1]).read_text()
marker='// FileTreeReadParquetALPVector explicitly'
a=s.index(marker);old=s[a:];expected=pathlib.Path('studies/3163/combined.go.txt').read_text().split(marker,1)[1]
assert old==marker+expected
suffix=p.joinpath('syntax.go.txt').read_text().split(marker,1)[1]
new=s[:a]+marker+suffix
patch=''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3))
p.joinpath('native.patch').write_text(patch)
PY
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$work/zeros3.go" "$blob" studies/3169 '^TestBacklogNativeALPVector(3163|Batch3169)$' producer_guard235_test.go owner_helpers1467_test.go studies/3169/out
