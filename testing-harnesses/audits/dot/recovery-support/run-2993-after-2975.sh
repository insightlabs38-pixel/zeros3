#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2975/out/qualification.exit)" = 0
test "$(cat studies/2991/out/qualification.exit)" = 0
base=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-2975-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2975/out/candidate.patch);fi
blob=$(cat studies/2975/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/2993/native.patch;then
 python - "$src/zeros3.go" <<'PY'
import pathlib,sys
base=pathlib.Path(sys.argv[1]).read_text();core=pathlib.Path('studies/2993/dense.go.txt').read_text()
pathlib.Path('studies/2993/engine.tmp.go').write_text(base+'\n'+core)
PY
 gofmt -w studies/2993/engine.tmp.go
 diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/2993/engine.tmp.go >studies/2993/native.patch || test "$?" = 1
 rm studies/2993/engine.tmp.go
fi
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$blob" studies/2993 '^TestBacklog(NativeTileDBDenseFragment2993|TileDBNativeSchema2975|TileDBGeneric2935)$' producer_guard235_test.go owner_helpers1467_test.go studies/2993/out >studies/2993/out-launch.txt 2>&1
