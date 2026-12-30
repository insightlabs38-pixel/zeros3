#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
w=$(mktemp -d "$TMPDIR/shell4957.XXXXXX");trap 'rm -rf "$w"' EXIT
python - "$w" <<'PY'
import sys,pathlib
p=pathlib.Path(sys.argv[1]);s=pathlib.Path('/tmp/zs-base235/zeros3.go').read_text()
a=s.index('type authPiece struct {');b=s.index('func unmarshalAuthRecord',a)
a2=s.index('type xdBaseRef struct {');b2=s.index('\n}',a2)+2
out='''package main
import("encoding/binary";"errors";"hash/crc32";"math/bits")
const(authMagic="ZS3B";authRecVersion=1;authFormRep=2;authFormDelta=3;authHardDepth=4;xdMaxBases=4;authMaxPieces=1<<21)
var errAuthLimit=errors.New("limit")
var errAuthCorrupt=errors.New("corrupt")
var castagnoliTable=crc32.MakeTable(crc32.Castagnoli)
type repRoot struct{}
func(*repRoot)marshal()([]byte,error){panic("not delta")}
type rgNode struct{sha [32]byte;size int64}
type rgGraph struct{nodes []*rgNode}
'''
(p/'shell.go').write_text(out+s[a2:b2]+'\n'+s[a:b]+'\n'+pathlib.Path('studies/4957/candidate.go.txt').read_text())
PY
cat >"$w/shell_test.go" <<'GO'
package main
import("testing";"math/rand")
func TestExact(t *testing.T){
 r:=rand.New(rand.NewSource(4957));g:=&rgGraph{nodes:[]*rgNode{{size:1},{size:127},{size:128},{size:-1},{size:1<<44}}}
 count:=0
 for _,n:=range []int64{0,1,127,128,16383,16384,1<<44,-1}{
 for _,k:=range []int{0,1,2,127,128,1025}{
 for _,b:=range []int{0,1,2,4,5}{
  ps:=make([]authPiece,k);for i:=range ps{ps[i].Len=int64(r.Uint64())}
  bases:=make([]int32,b);rec:=authRecord{Size:n,Gen:1,Form:authFormDelta,Depth:1,Sketch:make([]uint64,16),Pieces:ps}
  for i:=range bases{bases[i]=int32(i);rec.Bases=append(rec.Bases,xdBaseRef{g.nodes[i].sha,g.nodes[i].size})}
  expected,e:=rec.marshal();v,f:=rgDeltaShellSize(g,&rgNode{size:n},bases,ps);if v!=int64(len(expected))||(e!=nil)!=(f!=nil){t.Fatal(n,k,b,v,len(expected),e,f)};count++
 }}}
 t.Logf("%d exact fixed signed-conversion and budget cases",count)
}
GO
set +e
(cd "$w";go test -v shell.go shell_test.go)>studies/4957/out/preflight.txt 2>studies/4957/out/preflight-error.txt
x=$?;set -e;echo "$x" >studies/4957/out/preflight.exit;exit "$x"
