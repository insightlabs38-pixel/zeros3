#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
test "$(cat studies/2975/out/qualification.exit)" = 0
base=/workspace/scratch/59970b1bf780/zs-2936-src
test "$(git hash-object "$base/zeros3.go")" = "$(cat studies/2936/out/final-engine.txt)"
src=/workspace/scratch/59970b1bf780/zs-2975-src
mkdir -p "$src"
if ! test -s "$src/zeros3.go";then cp "$base/zeros3.go" "$src/zeros3.go";(cd "$src";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2975/out/candidate.patch);fi
blob=$(cat studies/2975/out/final-engine.txt);test "$(git hash-object "$src/zeros3.go")" = "$blob"
if ! test -s studies/2980/native.patch;then
 python - "$src/zeros3.go" <<'PY'
import pathlib,sys,re
base=pathlib.Path(sys.argv[1]).read_text();core=pathlib.Path('studies/2980/labels.go.txt').read_text()
a=base.index('type TileDBArraySchemaInfo struct {');b=base.index('\n}',a)
p=base[a:b]
p+='\n Labels []TileDBSchemaLabelInfo'
s=base[:a]+p+base[b:]
needle='if c.u32() != 0 {\n\t\treturn s, fmt.Errorf("dimension labels not qualified")\n\t}'
assert s.count(needle)==1
s=s.replace(needle,'n=c.count();s.Labels=make([]TileDBSchemaLabelInfo,0,n)\n for i:=0;i<n&&c.err==nil;i++{s.Labels=append(s.Labels,c.label(len(s.Dimensions)))}',1)
pathlib.Path('studies/2980/engine.tmp.go').write_text(s+'\n'+core)
PY
 gofmt -w studies/2980/engine.tmp.go
 diff -u --label a/zeros3.go "$src/zeros3.go" --label b/zeros3.go studies/2980/engine.tmp.go >studies/2980/native.patch || test "$?" = 1
 rm studies/2980/engine.tmp.go
fi
bash recovery-support/qualify-independent.sh "$src/zeros3.go" "$blob" studies/2980 '^TestBacklog(TileDBSchemaLabels2980|TileDBNativeSchema2975|NativeTileDBVariableCurrent2987|TileDBGeneric2935)$' producer_guard235_test.go owner_helpers1467_test.go studies/2980/out >studies/2980/out-launch.txt 2>&1
