#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
# Build only stub immutable-reader fragments, not a native engine.
sed -n '/^package main$/,/^GO$/p' studies/4115/preflight.sh | sed '$d' | sed 's/"encoding\/binary";/"encoding\/binary";"encoding\/json";"strconv";/' > "$w/preflight_test.go"
cat studies/4115/implementation.go.txt studies/4119/implementation.go.txt > "$w/zeros3.go"
# Materialize using an isolated copy to avoid confusing the fragment replay
# with a future production exact-parent patch.
cp studies/4122/materialize.py studies/4122/implementation.go.txt "$w/"
python "$w/materialize.py" "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 <native.patch)
cat >> "$w/preflight_test.go" <<'GO'
func TestFAIProofPreflight4122(t *testing.T){
 type Record struct{h,b []byte;r []FASTAFileLineRun}
 cases:=[]struct{rs []Record;want string}{
 {[]Record{{[]byte(">one\n"),[]byte("ACGT"),[]FASTAFileLineRun{{4,1,""}}}},"one\t4\t5\t4\t5\n"},
 {[]Record{{[]byte(">one\r\n"),[]byte("ACGT"),[]FASTAFileLineRun{{4,1,""}}}},"one\t4\t6\t4\t5\n"},
 {[]Record{{[]byte("> one label\r\n"),[]byte("aCGTAC"),[]FASTAFileLineRun{{4,1,"\r\n"},{2,1,"\r\n"}}}},"one\t6\t13\t4\t6\n"},
 {[]Record{{[]byte(">one\n"),[]byte("AC GT"),[]FASTAFileLineRun{{5,1,"\n"}}}},""},
 {[]Record{{[]byte(">one\n"),[]byte("AC\tGT"),[]FASTAFileLineRun{{5,1,"\n"}}}},""},
 {[]Record{{[]byte(">one\n"),[]byte(">two"),[]FASTAFileLineRun{{4,1,"\n"}}}},""},
 {[]Record{{[]byte(">one\n"),[]byte(";two"),[]FASTAFileLineRun{{4,1,"\n"}}}},""},
 {[]Record{{[]byte(">one\n"),[]byte("ACGT"),[]FASTAFileLineRun{{4,1,"\n"}}},{[]byte(">one other\n"),[]byte("AC"),[]FASTAFileLineRun{{2,1,"\n"}}}},""},
 {[]Record{{[]byte(">empty\n"),nil,nil},{[]byte(">one\n"),[]byte("AC"),[]FASTAFileLineRun{{2,1,"\n"}}}},""},
 {[]Record{{[]byte(">one\r"),[]byte("ACGTAC"),[]FASTAFileLineRun{{4,1,"\r"},{2,1,"\r"}}}},""},
 }
 for ii,q:=range cases{
  root:=[32]byte{1};s:=&Store{r:&FileTreeReader{root:fakeRoot(root),f:map[string][]byte{}}}
  layout:=FASTAFileLayout{Version:1};var raw []byte
  for j,r:=range q.rs{enc,e:=EncodeExactFASTARecord(r.b,int64(len(r.b))+1);if e!=nil{t.Fatal(e)};cp:=fmt.Sprintf("core%d",j);s.r.f[cp]=enc.Core;x:=FASTAFileRecordLayout{Header:r.h,CorePath:cp,CoreWireSHA:sha256.Sum256(enc.Core),CanonicalSHA:enc.CoreSHA,OriginalSHA:enc.OriginalSHA,Runs:r.r};if len(enc.Case)>0{x.CasePath=fmt.Sprintf("case%d",j);s.r.f[x.CasePath]=enc.Case;x.CaseWireSHA=sha256.Sum256(enc.Case)};layout.Records=append(layout.Records,x);raw=append(raw,r.h...);off:=0;for _,z:=range r.r{for k:=int64(0);k<z.Count;k++{raw=append(raw,r.b[off:off+int(z.LineBytes)]...);off+=int(z.LineBytes);raw=append(raw,z.Ending...)}}}
  b,e:=json.Marshal(layout);if e!=nil{t.Fatal(e)};s.r.f["layout"]=b
  lim:=FASTAFileViewLimits{FileBytes:1<<20,LayoutBytes:1<<20,TotalEncodedBytes:1<<20,Records:8,Runs:64,TotalExceptions:1024,Record:FASTARecordViewLimits{1<<20,1<<20,1024}}
  v,e:=s.FileTreeOpenFASTAFile(context.Background(),"x",1,"layout",root,sha256.Sum256(b),sha256.Sum256(raw),int64(len(raw)),lim);if e!=nil{t.Fatal(ii,e)}
  got,e:=v.FAI(context.Background(),1024);if q.want==""{if e==nil||got!=nil{t.Fatal(ii,"unexpected FAI")}}else{if e!=nil||string(got)!=q.want{t.Fatal(ii,string(got),e)};if got,e=v.FAI(context.Background(),int64(len(q.want))-1);e==nil||got!=nil{t.Fatal("cap")}}
  p:=make([]byte,len(raw));if n,e:=v.ReadAt(p,0);n!=len(raw)||e!=nil||!bytes.Equal(p,raw){t.Fatal("original source",ii,e)}
  v.Close()
 }
 t.Log("10 exact/unsupported byte-layout controls, source bytes exact in all cases; stub immutable ReaderAt")
}
GO
cat studies/4114/implementation.go.txt "$w/zeros3.go" >> "$w/preflight_test.go"
go test -v "$w/preflight_test.go" -run '^TestFAIProofPreflight4122$' > studies/4122/out/preflight.txt 2> studies/4122/out/preflight-error.txt || { rc=$?;echo "$rc" > studies/4122/out/preflight.exit;exit "$rc"; };echo 0 > studies/4122/out/preflight.exit
