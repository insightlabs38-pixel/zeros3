#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4477_INPUT="$base/zs-hdf4477" ZS4480_INPUT="$base/zs-hdf4480" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hdf4479.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/hdf.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4460/implementation.go.txt').read_text()+'\n'+pathlib.Path('studies/4467/implementation.go.txt').read_text()
for n in (4470,4473,4476,4479):
 ns={};exec(pathlib.Path(f'studies/{n}/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path(f'studies/{n}/implementation.go.txt').read_text()
pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes";"sort";"strings")\n'+s)
PY
cp studies/4479/regression_test.go "$w/"
set +e
(cd "$w";go test -v hdf.go regression_test.go) >studies/4479/out/preflight.txt 2>studies/4479/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4479/out/preflight.exit;exit "$x"
