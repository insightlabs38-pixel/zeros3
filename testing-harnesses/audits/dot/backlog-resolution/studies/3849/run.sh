#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/xz3818.XXXXXX");trap 'rm -rf "$w"' EXIT
cat studies/3849/standalone.go.txt >"$w/main.go"
sed '/^func DecodeXZConcatenated(/,$d' studies/3775/outer.go.txt >>"$w/main.go"
python - "$w/main.go" <<'PY'
from pathlib import Path
import sys
s=Path('studies/3775/outer.go.txt').read_text();s=s[s.index('func planXZStreams('):s.index('func DecodeXZConcatenated(')]
s=s.replace('func planXZStreams(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int)','func walkReverse3818(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int,emit func(XZStreamExtent)error)')
s=s.replace('var rev []XZStreamExtent','count:=0').replace('len(rev)','count')
a='rev=append(rev,XZStreamExtent{Offset:start,Wire:end-start,Raw:raw,Blocks:blocks,Padding:pad,Flags:f[9]});total+=raw;end=start'
b='if e:=emit(XZStreamExtent{Offset:start,Wire:end-start,Raw:raw,Blocks:blocks,Padding:pad,Flags:f[9]});e!=nil{return nil,e};count++;total+=raw;end=start'
assert s.count(a)==1;s=s.replace(a,b)
assert s.count('slices.Reverse(rev);return rev,nil')==1
s=s.replace('slices.Reverse(rev);return rev,nil','return nil,nil')
with Path(sys.argv[1]).open('a') as f:f.write(s)
PY
go run "$w/main.go" studies/3849/out/producers.json
