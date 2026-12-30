#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4443_INPUT="$base/zs-h5sz4443" ZS4446_INPUT="$base/zs-h5sz4446" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/szip4445.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/szip.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4414/implementation.go.txt').read_text();ns={};exec(pathlib.Path('studies/4417/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path('studies/4417/implementation.go.txt').read_text();ns={};exec(pathlib.Path('studies/4445/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path('studies/4445/implementation.go.txt').read_text();pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"fmt";"math";"encoding/binary")\n'+s)
PY
cp studies/4445/regression_test.go "$w/"
set +e
(cd "$w";go test -v szip.go regression_test.go) >studies/4445/out/preflight.txt 2>studies/4445/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4445/out/preflight.exit;exit "$x"
