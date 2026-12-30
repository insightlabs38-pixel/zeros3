#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
# Reuse the exact mock immutable-reader boundary, not a native claim.
sed -n '/^package main$/,/^GO$/p' studies/4115/preflight.sh | sed '$d' | sed 's/"encoding\/binary";/"encoding\/binary";"encoding\/json";/' > "$w/preflight_test.go"
cat >> "$w/preflight_test.go" <<'GO'
func TestFASTAFileViewPreflight4119(t *testing.T) {
 rng:=rand.New(rand.NewSource(4119))
 for i:=0;i<128;i++ {
    root:=[32]byte{1};s:=&Store{r:&FileTreeReader{root:fakeRoot(root),f:map[string][]byte{}}}
    layout:=FASTAFileLayout{Version:1};var original []byte;records:=1+rng.Intn(3)
    for j:=0;j<records;j++{
       r:=FASTAFileRecordLayout{Header:[]byte(fmt.Sprintf(">record-%d\\r\\n",j)),CorePath:fmt.Sprintf("core/%d",j)}
       original=append(original,r.Header...);var body []byte
       for k:=0;k<1+rng.Intn(4);k++ {
          line:=rng.Intn(128);if i==127&&k==0{line=131111};count:=1+rng.Intn(4)
          ending:=[]string{"\\r","\\n","\\r\\n"}[rng.Intn(3)]
          r.Runs=append(r.Runs,FASTAFileLineRun{int64(line),int64(count),ending})
          for q:=0;q<count;q++ {p:=make([]byte,line);for m:=range p{p[m]="ACGTacgtNn-"[rng.Intn(11)]};body=append(body,p...);original=append(original,p...);original=append(original,ending...)}
       }
       enc,e:=EncodeExactFASTARecord(body,int64(len(body))+1);if e!=nil{t.Fatal(e)}
       s.r.f[r.CorePath]=enc.Core;r.CoreWireSHA=sha256.Sum256(enc.Core);r.CanonicalSHA=enc.CoreSHA;r.OriginalSHA=enc.OriginalSHA
       if len(enc.Case)>0{r.CasePath=fmt.Sprintf("case/%d",j);s.r.f[r.CasePath]=enc.Case;r.CaseWireSHA=sha256.Sum256(enc.Case)}
       layout.Records=append(layout.Records,r)
    }
    b,e:=json.Marshal(layout);if e!=nil{t.Fatal(e)};s.r.f["layout"]=b
    lim:=FASTAFileViewLimits{FileBytes:int64(len(original)),LayoutBytes:int64(len(b)),TotalEncodedBytes:32<<20,Records:4,Runs:32,TotalExceptions:1<<20,Record:FASTARecordViewLimits{16<<20,16<<20,1<<20}}
    v,e:=s.FileTreeOpenFASTAFile(context.Background(),"test",1,"layout",root,sha256.Sum256(b),sha256.Sum256(original),int64(len(original)),lim)
    if e!=nil{t.Fatal(i,e)}
    if v.Size()!=int64(len(original)){t.Fatal("size")}
    for k:=0;k<40;k++{
        off:=rng.Intn(len(original)+1);n:=rng.Intn(1024);if k==0{off=0;n=len(original)};p:=make([]byte,n);got,e:=v.ReadAt(p,int64(off));want:=min(n,len(original)-off)
        if got!=want||want<n&&e!=io.EOF||want==n&&e!=nil||!bytes.Equal(p[:want],original[off:off+want]){t.Fatal(i,off,n,got,e)}
    }
    if e=v.Close();e!=nil{t.Fatal(e)}
    if v,e:=s.FileTreeOpenFASTAFile(context.Background(),"test",1,"layout",root,sha256.Sum256(b),[32]byte{99},int64(len(original)),lim);e==nil{v.Close();t.Fatal("wrong source")}
 }
 t.Log("128 deterministic source-layout files, 5120 selected/whole byte reads, mixed wrapping, blank lines, exact source verification, wide row; stub immutable ReaderAt only")
}
GO
# The shell heredoc above is literal; Go escapes must represent actual line endings.
sed -i 's/\\\\r/\\r/g;s/\\\\n/\\n/g' "$w/preflight_test.go"
cat studies/4114/implementation.go.txt studies/4115/implementation.go.txt studies/4119/implementation.go.txt >> "$w/preflight_test.go"
go test -v "$w/preflight_test.go" -run '^TestFASTAFileViewPreflight4119$' > studies/4119/out/preflight.txt 2> studies/4119/out/preflight-error.txt || { rc=$?;echo "$rc" > studies/4119/out/preflight.exit;exit "$rc"; };echo 0 > studies/4119/out/preflight.exit
