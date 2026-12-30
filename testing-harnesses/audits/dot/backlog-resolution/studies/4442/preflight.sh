#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4407_INPUT="$base/zs-grib4407" ZS4412_INPUT="$base/zs-aec4412" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/aec4442.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/aec.go" <<'PY'
import pathlib,sys
ns={};exec(pathlib.Path('studies/4442/transform.py').read_text(),ns)
pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes")\n'+ns['transform'](pathlib.Path('studies/4414/implementation.go.txt').read_text())+'\n'+pathlib.Path('studies/4442/implementation.go.txt').read_text())
PY
cp studies/4442/regression_test.go "$w/"
set +e
(cd "$w";go test -v aec.go regression_test.go) >studies/4442/out/preflight.txt 2>studies/4442/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4442/out/preflight.exit;exit "$x"
