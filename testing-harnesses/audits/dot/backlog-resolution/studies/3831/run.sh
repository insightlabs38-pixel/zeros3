#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/mumbling3831.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3831/builder.go.txt studies/3830/encode.go.txt >"$w/main.go"
python - "$w/main.go" <<'PY'
from pathlib import Path
import sys
# Exact canonical descriptor/payload finishing logic from 3830, not a new
# encoding interpretation. Only count/length parameters are substituted.
s=Path('studies/3830/encode.go.txt').read_text()
a=s.index(' out:=[]byte{1,byte(len(positions))');b=s.index('\nfunc mumblingAppendBits',a)
s=s[a:b].replace('len(positions)','total')
with Path(sys.argv[1]).open('a') as f:f.write('\nfunc encodeMumblingParts3831(ctx context.Context,desc,payload []byte,total int)([]byte,error){\n n:=len(desc)\n'+s)
PY
go run "$w/main.go"
