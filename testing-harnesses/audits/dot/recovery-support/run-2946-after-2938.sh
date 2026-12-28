#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2938/out/qualification.exit)" = 0
test "$(cat studies/2942/out/qualification.exit)" = 0
source2936=/workspace/scratch/59970b1bf780/zs-2936-src
mkdir -p "$source2936"
if ! test -s "$source2936/zeros3.go";then cp /tmp/zs-base235/zeros3.go "$source2936/zeros3.go";(cd "$source2936";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2936/out/candidate.patch);fi
test "$(git hash-object "$source2936/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-2938-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then cp "$source2936/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2938/out/candidate.patch);fi
blob=$(cat studies/2938/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/2946/native.patch;then
 python - "$src/zeros3.go" <<'PY'
import pathlib,sys
base=pathlib.Path(sys.argv[1]).read_text();core=pathlib.Path('studies/2946/batch.go.txt').read_text()
needle='// FileTreeInfo describes one file, directory or link.'
assert base.count(needle)==1
pathlib.Path('studies/2946/engine.tmp.go').write_text(base.replace(needle,core+'\n'+needle,1))
PY
 gofmt -w studies/2946/engine.tmp.go
 diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/2946/engine.tmp.go >studies/2946/native.patch || test "$?" = 1
 rm studies/2946/engine.tmp.go
fi
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$blob" studies/2946 '^TestBacklogTileDB(Generic2935|PhysicalMetadata2938|PhysicalSelection2946)$' producer_guard235_test.go owner_helpers1467_test.go studies/2946/out >studies/2946/out-launch.txt 2>&1
