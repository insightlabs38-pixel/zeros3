#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
cat > "$w/preflight_test.go" <<'GO'
package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"math";"math/rand";"reflect";"testing")
type FASTAFileLineRun struct{LineBytes,Count int64;Ending string}
type FASTAFileRecordLayout struct{Header []byte;CorePath,CasePath string;CoreWireSHA,CaseWireSHA,CanonicalSHA,OriginalSHA [32]byte;Runs []FASTAFileLineRun}
type FASTAFileLayout struct{Version int;Records []FASTAFileRecordLayout}
func fastaRecordVarSize(v uint64)int{n:=1;for v>=128{v>>=7;n++};return n}
func TestCompactLayoutPreflight4136(t *testing.T){
 rng:=rand.New(rand.NewSource(4136))
 for i:=0;i<512;i++{
   var layout FASTAFileLayout;layout.Version=1
   for j:=0;j<1+rng.Intn(5);j++{
    x:=FASTAFileRecordLayout{Header:[]byte(fmt.Sprintf(">file %d-%d\n",i,j)),CoreWireSHA:sha256.Sum256([]byte(fmt.Sprintf("core%d-%d",i,j))),CanonicalSHA:sha256.Sum256([]byte(fmt.Sprintf("canonical%d-%d",i,j)))}
    x.CorePath=fmt.Sprintf("/core-%x",x.CoreWireSHA);x.OriginalSHA=x.CanonicalSHA
    if j%2==1{x.CaseWireSHA=sha256.Sum256([]byte(fmt.Sprintf("case%d-%d",i,j)));x.CasePath=fmt.Sprintf("/case-%x",x.CaseWireSHA);x.OriginalSHA=sha256.Sum256([]byte(fmt.Sprintf("original%d-%d",i,j)))}
    for k:=0;k<rng.Intn(5);k++{x.Runs=append(x.Runs,FASTAFileLineRun{int64(rng.Intn(1024)),int64(1+rng.Intn(100)),[]string{"","\n","\r","\r\n"}[rng.Intn(4)]})}
    layout.Records=append(layout.Records,x)
   }
   b,e:=EncodeFASTAFileLayout(layout);if e!=nil||string(b[:4])!="FAL2"{t.Fatal(i,e)}
   x,e:=decodeFASTAFileLayout(b,16,64);if e!=nil||!reflect.DeepEqual(x,layout){t.Fatal("exact codec",i,e)}
   if i<32{for k:=4;k<len(b);k++{if _,e=decodeFASTAFileLayout(b[:k],16,64);e==nil{t.Fatal("truncated",i,k)}}}
   if _,e=decodeFASTAFileLayout(append(bytes.Clone(b),0),16,64);e==nil{t.Fatal("tail")}
   custom:=layout;custom.Records=append([]FASTAFileRecordLayout(nil),layout.Records...);custom.Records[0].CorePath="/other";j,e:=EncodeFASTAFileLayout(custom);if e!=nil||j[0]!='{'{t.Fatal("JSON fallback",e)}
   x,e=decodeFASTAFileLayout(j,16,64);if e!=nil||!reflect.DeepEqual(x,custom){t.Fatal("exact old JSON",i,e)}
 }
 t.Log("512 deterministic compact/JSON layout identities; truncated and trailing controls; pure metadata codec only")
}
GO
cat studies/4136/implementation.go.txt >> "$w/preflight_test.go"
go test -v "$w/preflight_test.go" -run '^TestCompactLayoutPreflight4136$' > studies/4136/out/preflight.txt 2> studies/4136/out/preflight-error.txt || { rc=$?;echo "$rc" > studies/4136/out/preflight.exit;exit "$rc"; };echo 0 > studies/4136/out/preflight.exit
