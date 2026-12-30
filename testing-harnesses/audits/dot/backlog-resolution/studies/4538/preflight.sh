#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4529_INPUT="$base/zs-hdf4529" ZS4532_INPUT="$base/zs-hdf4532" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hdf4538.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/hdf.go" <<'PY'
import pathlib,sys
s='\n'.join(pathlib.Path(f'studies/{n}/implementation.go.txt').read_text() for n in (4460,4467,4521,4531,4535));ns={};exec(pathlib.Path('studies/4538/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path('studies/4538/implementation.go.txt').read_text();pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes";"sort";"strings";"unicode/utf8")\n'+s)
PY
cp studies/4538/regression_test.go "$w/"
set +e
(cd "$w";go test -v hdf.go regression_test.go) >studies/4538/out/preflight.txt 2>studies/4538/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4538/out/preflight.exit;exit "$x"
