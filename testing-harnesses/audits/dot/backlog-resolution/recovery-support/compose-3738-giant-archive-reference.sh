#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
w=$1
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for n in 3540 3548;do test "$(cat studies/$n/out/qualification.exit)" = 0;(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
test "$(cat studies/3651/out/qualification.exit)" = 0
test "$(cat studies/3651/out/final-engine.txt)" = 5969c9b4d918d1fa6a17a94a6f09d2e00c76202f
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3651/native.patch)
test "$(git hash-object "$w/zeros3.go")" = 5e3644b2bbe8be08c06d6ba1797ea6a595a4fbfd
# Only raw archive semantics: the source guard of each independently qualified
# patch stays in its own qualification, never combined into this test reference.
mkdir "$w/archive"
cp /tmp/zs-base235/zeros3.go "$w/archive/zeros3.go"
(cd "$w/archive";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3735/native.patch)
test "$(git hash-object "$w/archive/zeros3.go")" = "$(cat studies/3735/out/candidate-engine.txt)"
python - "$w" <<'PY2'
import pathlib,sys,hashlib
w=pathlib.Path(sys.argv[1])
patch=pathlib.Path('studies/3735/native.patch').read_bytes()
last=patch.rindex(b'\n@@ ')
assert patch[last:last+16].startswith(b'\n@@ -342172,3 ')
(w/'archive-nontail.patch').write_bytes(patch[:last]+b'\n')
src=(w/'archive/zeros3.go').read_bytes()
at=src.index(b'\ntype archivePeriodRun struct')
suffix=src[at:]
assert suffix.count(b'func archiveVolumePeriods(')==1
(w/'archive-suffix.bin').write_bytes(suffix)
print('exact appended archive declarations',len(suffix),hashlib.sha256(suffix).hexdigest())
PY2
(cd "$w";patch --fuzz=0 -p1 <archive-nontail.patch)
test "$(grep -c '^type archivePeriodRun struct' "$w/zeros3.go" || true)" = 0
cat "$w/archive-suffix.bin" >>"$w/zeros3.go"
git hash-object "$w/zeros3.go"
sha256sum "$w/zeros3.go"
