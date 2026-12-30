#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4553_INPUT="$base/zs-fs4553" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/apfs4565.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/apfs.go" <<'PY'
import pathlib,sys
s='\n'.join(pathlib.Path(f'studies/{n}/implementation.go.txt').read_text() for n in (4561,4562));ns={};exec(pathlib.Path('studies/4565/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path('studies/4565/implementation.go.txt').read_text();pathlib.Path(sys.argv[1]).write_text('package main\nimport("context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"strings";"unicode/utf8")\n'+s)
PY
cp studies/4565/regression_test.go "$w/";cp studies/4561/regression_test.go "$w/checkpoint_test.go";cp studies/4562/regression_test.go "$w/leaf_test.go"
set +e
(cd "$w";go test -v apfs.go regression_test.go checkpoint_test.go leaf_test.go) >studies/4565/out/preflight.txt 2>studies/4565/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4565/out/preflight.exit;exit "$x"
