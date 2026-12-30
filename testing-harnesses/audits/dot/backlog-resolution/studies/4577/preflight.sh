#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4566_INPUT="$base/zs-f2fs4566" ZS4575_INPUT="$base/zs-f2fs4575" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/f2fs4577.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/f2fs.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4569/implementation.go.txt').read_text();ns={};exec(pathlib.Path('studies/4577/transform.py').read_text(),ns);s=ns['transform'](s);pathlib.Path(sys.argv[1]).write_text('package main\nimport("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash/crc32";"io";"math";"sort")\n'+s)
PY
cp studies/4577/regression_test.go "$w/";cp studies/4569/regression_test.go "$w/selected_test.go"
set +e
(cd "$w";go test -v f2fs.go regression_test.go selected_test.go) >studies/4577/out/preflight.txt 2>studies/4577/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4577/out/preflight.exit;exit "$x"
