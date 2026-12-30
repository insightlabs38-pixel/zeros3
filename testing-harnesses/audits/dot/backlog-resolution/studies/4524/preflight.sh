#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4522_INPUT="$base/zs-hdf4522" ZS4514_INPUT="$base/zs-hdf4514" ZS4511_INPUT="$base/zs-hdf4511" ZS4508_INPUT="$base/zs-hdf4508" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hdf4524.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/hdf.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4460/implementation.go.txt').read_text()+'\n'+pathlib.Path('studies/4467/implementation.go.txt').read_text()
for n in (4470,4473,4510,4513,4524):
 ns={};exec(pathlib.Path(f'studies/{n}/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path(f'studies/{n}/implementation.go.txt').read_text()
pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes";"sort";"strings")\n'+s)
PY
cp studies/4524/regression_test.go "$w/"
set +e
(cd "$w";go test -v hdf.go regression_test.go) >studies/4524/out/preflight.txt 2>studies/4524/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4524/out/preflight.exit;exit "$x"
