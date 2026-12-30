#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOMAXPROCS=2 GOTOOLCHAIN=local
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
w=$(mktemp -d "$TMPDIR/fitssplit4255.XXXXXX");trap 'rm -rf "$w"' EXIT
cp studies/4255/main.go.txt "$w/main.go"
python - "$w/main.go" <<'PY'
import pathlib,sys,re
s=pathlib.Path('/tmp/zs-base235/zeros3.go').read_text();p=pathlib.Path(sys.argv[1]);code=p.read_text()
names=('cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed','cdcMaskLookback')
code+='\nconst (\n'
for n in names:
 m=re.search(r'^\s*(?:const )?'+n+r'\s*=.*$',s,re.M);assert m;code+='\t'+m.group(0).strip().replace('const ','',1)+'\n'
code+=')\n'
a=s.index('var gearTable =');b=s.index('// =============================================================================\n// 3a.',a);code+=s[a:b];p.write_text(code)
PY
(cd "$w";go run main.go "$base/zs-fits4252" /tmp/zs-resume/studies/4252/out/result.json) >studies/4255/out/result.json 2>studies/4255/out/error.txt
