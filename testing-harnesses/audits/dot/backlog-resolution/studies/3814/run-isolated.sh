#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/xz3814-isolated.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3771/native.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3814/native.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3814/out/preflight-engine.txt)"
python - "$w" <<'PY'
from pathlib import Path
import sys,hashlib
w=Path(sys.argv[1]);s=(w/'zeros3.go').read_text()
a=s.index('type xzStreamLead struct');b=s.index('func readXZStreamLeads',a);c=s.index('// SPDX-License-Identifier: 0BSD',b)
part=s[a:b]+s[c:]
assert part.count('func xzStreamARM64Inverse(')==1 and part.count('func xzStreamRISCVInverse(')==1
assert hashlib.sha256(part.encode()).hexdigest()=='f1ce50584ec8c991f69632e5a67458633d019272c432ec5d79c7fb7728922791'
(w/'stage.go').write_text('package main\nimport("encoding/binary";"io")\n'+part)
test=Path('studies/3814/regression_test.go').read_text();test=test[test.index('func TestBacklogNativeArchStage3814'):]
(w/'stage_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"testing")\n'+test)
print('exact stage bytes',len(part),hashlib.sha256(part.encode()).hexdigest())
PY
export GOCACHE=/tmp/zs-resume/cache GOTOOLCHAIN=local GOPROXY=off
(cd "$w";"$base/zs-dot.xdz0Ui/toolchain/go/bin/go" test -v stage.go stage_test.go)
