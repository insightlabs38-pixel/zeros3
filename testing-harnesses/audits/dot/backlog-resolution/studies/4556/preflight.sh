#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4553_INPUT="$base/zs-fs4553" ZS4550_INPUT="$base/zs-ntfs4550" ZS4540_INPUT="$base/zs-ntfs4540" ZS4542_INPUT="$base/zs-ntfs4542" ZS4544_INPUT="$base/zs-ntfs4544" ZS4547_INPUT="$base/zs-ntfs4547" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/ntfs4556.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w/ntfs.go" <<'PY'
import pathlib,sys
s=pathlib.Path('studies/4546/implementation.go.txt').read_text()
for n in (4549,4552,4556):
 ns={};exec(pathlib.Path(f'studies/{n}/transform.py').read_text(),ns);s=ns['transform'](s)+'\n'+pathlib.Path(f'studies/{n}/implementation.go.txt').read_text()
pathlib.Path(sys.argv[1]).write_text('package main\nimport("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"sort";"strings")\n'+s)
PY
cp studies/4556/regression_test.go "$w/"
cp studies/4546/regression_test.go "$w/stream_test.go";cp studies/4549/regression_test.go "$w/root_test.go";cp studies/4552/regression_test.go "$w/attr_test.go"
set +e
(cd "$w";go test -v ntfs.go regression_test.go stream_test.go root_test.go attr_test.go) >studies/4556/out/preflight.txt 2>studies/4556/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4556/out/preflight.exit;exit "$x"
