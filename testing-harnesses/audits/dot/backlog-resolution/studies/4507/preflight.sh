#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4493_INPUT="$base/zs-hdf4493" ZS4505_INPUT="$base/zs-hdf4505" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/hdf4507.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/hdf.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4486/implementation.go.txt').read_text()+'\n'+pathlib.Path('studies/4488/implementation.go.txt').read_text();ns={};exec(pathlib.Path('studies/4492/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path('studies/4492/implementation.go.txt').read_text();ns={};exec(pathlib.Path('studies/4507/transform.py').read_text(),ns);s=ns['transform'](s);pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"fmt";"math";"encoding/binary";"io";"bytes";"compress/zlib")\n'+s)
PY
cp studies/4507/regression_test.go "$w/"
set +e
(cd "$w";go test -v hdf.go regression_test.go) >studies/4507/out/preflight.txt 2>studies/4507/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4507/out/preflight.exit;exit "$x"
