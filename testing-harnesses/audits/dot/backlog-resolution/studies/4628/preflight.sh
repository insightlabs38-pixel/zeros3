#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4614_INPUT="$base/zs-ufs4614" ZS4619_INPUT="$base/zs-ufs4619" ZS4625_INPUT="$base/zs-ufs4625" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/ufs4628.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/ufs.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4617/implementation.go.txt').read_text()
for n in (4622,4628):
 d={};exec(pathlib.Path(f'studies/{n}/transform.py').read_text(),d);s=d['transform'](s)+'\n'+pathlib.Path(f'studies/{n}/implementation.go.txt').read_text()
pathlib.Path(sys.argv[1]).write_text('package main\nimport("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"hash/crc32";"io";"math";"sort";"strings";"unicode/utf8")\n'+s)
PY
cp studies/4628/regression_test.go "$w/";cp studies/4622/regression_test.go "$w/indirect_test.go";cp studies/4617/regression_test.go "$w/prior_test.go"
set +e
(cd "$w";go test -v ufs.go regression_test.go indirect_test.go prior_test.go)>studies/4628/out/preflight.txt 2>studies/4628/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4628/out/preflight.exit;exit "$x"
