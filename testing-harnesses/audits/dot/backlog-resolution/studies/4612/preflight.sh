#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4600_INPUT="$base/zs-xfs4600" ZS4605_INPUT="$base/zs-xfs4605" ZS4609_INPUT="$base/zs-xfs4609" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
test -f "$base/zs-xfs4605/source.xfs" || python studies/4605/restore.py "$base/zs-xfs4605" >/dev/null
test -f "$base/zs-xfs4609/source.xfs" || python studies/4609/restore.py "$base/zs-xfs4609" >/dev/null
w=$(mktemp -d "$TMPDIR/xfs4612.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/xfs.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4603/implementation.go.txt').read_text()
for n in (4608,4612):
 d={};exec(pathlib.Path(f'studies/{n}/transform.py').read_text(),d);s=d['transform'](s)+'\n'+pathlib.Path(f'studies/{n}/implementation.go.txt').read_text()
pathlib.Path(sys.argv[1]).write_text('package main\nimport("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"hash/crc32";"io";"math";"sort";"strings";"unicode/utf8")\n'+s)
PY
cp studies/4612/regression_test.go "$w/"
cp studies/4608/regression_test.go "$w/block_test.go";cp studies/4603/regression_test.go "$w/prior_test.go"
set +e
(cd "$w";go test -v xfs.go regression_test.go block_test.go prior_test.go)>studies/4612/out/preflight.txt 2>studies/4612/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4612/out/preflight.exit;exit "$x"
