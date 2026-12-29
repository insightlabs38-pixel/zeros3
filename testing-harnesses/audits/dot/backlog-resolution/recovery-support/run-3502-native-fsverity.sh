#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3502/out/qualification.exit;then exit 0;fi
bash recovery-support/restore-fsverity3499.sh
d="$base/zs-fsverity3499";mkdir -p "$d/source"
python - "$d" <<'PY'
import pathlib,json,sys,subprocess
d=pathlib.Path(sys.argv[1]);r=json.load(open('studies/3499/out/result.json'));seen=set()
for x in r['rows']:
 if x['name'] in seen:continue
 seen.add(x['name']);src=pathlib.Path(x['source']);dst=d/'source'/x['name']
 if not dst.exists():subprocess.run(['cp','--sparse=always',str(src),str(dst)],check=True)
PY
python studies/3502/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3502 '^TestBacklogNativeFSVerity3502$' producer_guard235_test.go owner_helpers1467_test.go studies/3502/out
