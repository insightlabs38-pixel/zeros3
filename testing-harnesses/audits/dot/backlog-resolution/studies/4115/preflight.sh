#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
cat > "$w/preflight_test.go" <<'GO'
package main
import("bufio";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math";"math/rand";"sort";"sync";"testing")
type FileTreeFileReader struct{ *bytes.Reader; Info struct{Size int64} }
type fakeRoot [32]byte
func(r fakeRoot) Commitment()[32]byte{return [32]byte(r)}
type FileTreeReader struct {root fakeRoot; f map[string][]byte}
func(r *FileTreeReader) Open(path string)(*FileTreeFileReader,error){p,ok:=r.f[path];if !ok{return nil,fmt.Errorf("absent")};f:=&FileTreeFileReader{Reader:bytes.NewReader(p)};f.Info.Size=int64(len(p));return f,nil}
func(r *FileTreeReader) Close()error{return nil}
type Store struct{r *FileTreeReader}
func(s *Store) FileTreeOpenReader(id string,gen uint64)(*FileTreeReader,error){return s.r,nil}
func TestFASTAViewPreflight4115(t *testing.T){
 rng:=rand.New(rand.NewSource(4115))
 for i:=0;i<512;i++{
    n:=rng.Intn(8192);if i<16{n=i};if i==511{n=131119}
    raw:=make([]byte,n);for j:=range raw{a:=[]byte("ACGTacgtTNn-\x00\xff");if i%3==0{raw[j]=byte(rng.Intn(256))}else if i%3==1{raw[j]=a[rng.Intn(len(a))]}else{raw[j]=a[rng.Intn(8)];if j%997==0{raw[j]=a[9]}}}
    enc,e:=EncodeExactFASTARecord(raw,int64(n)+1);if e!=nil{t.Fatal(e)}
    root:=[32]byte{1};s:=&Store{r:&FileTreeReader{root:fakeRoot(root),f:map[string][]byte{"core":enc.Core}}}
    name:="";side:=[32]byte{};if len(enc.Case)>0{name="case";side=sha256.Sum256(enc.Case);s.r.f[name]=enc.Case}
    v,e:=s.FileTreeOpenFASTARecord(context.Background(),"a",1,"core",name,root,sha256.Sum256(enc.Core),side,enc.CoreSHA,enc.OriginalSHA,FASTARecordViewLimits{int64(n)+1,int64(len(enc.Core)+len(enc.Case)),n})
    if e!=nil{t.Fatal(i,e)}
    for k:=0;k<20;k++{off:=rng.Intn(n+1);count:=rng.Intn(128);if k==0{off=0;count=n};p:=make([]byte,count);got,e:=v.ReadAt(p,int64(off));want:=min(count,n-off);if got!=want||want<count&&e!=io.EOF||want==count&&e!=nil||!bytes.Equal(p[:want],raw[off:off+want]){t.Fatal(i,off,count,got,e)}}
    if e=v.Close();e!=nil{t.Fatal(e)}
 }
 t.Log("512 deterministic whole and selected source byte controls across raw, packed, mixed case, arbitrary bytes and boundary geometry; stub immutable ReaderAt only")
}
GO
cat studies/4114/implementation.go.txt studies/4115/implementation.go.txt >> "$w/preflight_test.go"
go test -v "$w/preflight_test.go" -run '^TestFASTAViewPreflight4115$' > studies/4115/out/preflight.txt 2> studies/4115/out/preflight-error.txt || { rc=$?; echo "$rc" > studies/4115/out/preflight.exit; exit "$rc"; };echo 0 > studies/4115/out/preflight.exit
