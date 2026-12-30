#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-resume/cache
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
sed -n '/^package main$/,/^GO$/p' studies/4115/preflight.sh | sed '$d' | sed 's/"encoding\/binary";/"encoding\/binary";"encoding\/json";/' > "$w/preflight_test.go"
cat >> "$w/preflight_test.go" <<'GO'
func TestCompositeViewPreflight4125(t *testing.T){
 root:=[32]byte{1};s:=&Store{r:&FileTreeReader{root:fakeRoot(root),f:map[string][]byte{}}}
 body:=bytes.Repeat([]byte("aCGTn"),32768);enc,e:=EncodeExactFASTARecord(body,int64(len(body))+1);if e!=nil{t.Fatal(e)}
 s.r.f["core"]=enc.Core;s.r.f["case"]=enc.Case
 header:=[]byte(">body\r\n");layout:=FASTAFileLayout{Version:1,Records:[]FASTAFileRecordLayout{{Header:header,CorePath:"core",CasePath:"case",CoreWireSHA:sha256.Sum256(enc.Core),CaseWireSHA:sha256.Sum256(enc.Case),CanonicalSHA:enc.CoreSHA,OriginalSHA:enc.OriginalSHA,Runs:[]FASTAFileLineRun{{5,32768,"\r\n"}}}}}
 b,e:=json.Marshal(layout);if e!=nil{t.Fatal(e)};s.r.f["layout"]=b
 raw:=append([]byte(nil),header...);for i:=0;i<len(body);i+=5{raw=append(raw,body[i:i+5]...);raw=append(raw,'\r','\n')}
 literal:=[]byte("literal prefix\x00\xffsuffix");s.r.f["literal"]=literal
 m:=CompositeByteManifest{Version:1,Sources:[]CompositeByteSource{{Kind:"raw",Path:"literal",Size:int64(len(literal)),SHA:sha256.Sum256(literal)},{Kind:"fasta",Path:"layout",Size:int64(len(raw)),SHA:sha256.Sum256(raw),LayoutSHA:sha256.Sum256(b)}},Spans:[]CompositeByteSpan{{0,0,7},{1,5,70001},{0,7,9},{1,int64(len(raw))-19,19},{1,0,int64(len(raw))},{0,16,int64(len(literal))-16}}}
 var expected []byte;for _,q:=range m.Spans{source:=literal;if q.Source==1{source=raw};expected=append(expected,source[q.Offset:q.Offset+q.Length]...)}
 mb,e:=json.Marshal(m);if e!=nil{t.Fatal(e)};s.r.f["manifest"]=mb
 lim:=CompositeByteLimits{OutputBytes:1<<20,ManifestBytes:1<<20,TotalSourceBytes:1<<20,Sources:4,Spans:32,TotalFASTAEncodedBytes:1<<20,TotalFASTALayoutBytes:1<<20,TotalFASTAExceptions:1<<20,FASTA:FASTAFileViewLimits{FileBytes:1<<20,LayoutBytes:1<<20,TotalEncodedBytes:1<<20,Records:4,Runs:32,TotalExceptions:1<<20,Record:FASTARecordViewLimits{1<<20,1<<20,1<<20}}}
 ctx:=context.Background();h:=sha256.Sum256(expected);mh:=sha256.Sum256(mb)
 v,e:=s.FileTreeOpenCompositeBytes(ctx,"tree",1,"manifest",root,mh,h,int64(len(expected)),lim);if e!=nil{t.Fatal(e)}
 rng:=rand.New(rand.NewSource(4125));for i:=0;i<256;i++{off:=rng.Intn(len(expected)+1);n:=rng.Intn(131072);if i==0{off=0;n=len(expected)};p:=make([]byte,n);got,e:=v.ReadAt(p,int64(off));want:=min(n,len(expected)-off);if got!=want||want<n&&e!=io.EOF||want==n&&e!=nil||!bytes.Equal(p[:want],expected[off:off+want]){t.Fatal(i,off,n,got,e)}}
 v.Close()
 refuse:=func(r,man,sha [32]byte,l CompositeByteLimits){t.Helper();if bad,e:=s.FileTreeOpenCompositeBytes(ctx,"tree",1,"manifest",r,man,sha,int64(len(expected)),l);e==nil{bad.Close();t.Fatal("unverified proof")}}
 refuse([32]byte{2},mh,h,lim);refuse(root,[32]byte{2},h,lim);refuse(root,mh,[32]byte{2},lim)
 short:=lim;short.TotalSourceBytes=1;refuse(root,mh,h,short);short=lim;short.TotalFASTAEncodedBytes=1;refuse(root,mh,h,short);short=lim;short.Spans=1;refuse(root,mh,h,short)
 t.Log("256 exact raw/normalized-source composite ranges, repeated and crossing spans, identity and aggregate caps; stub immutable ReaderAt")
}
GO
cat studies/4114/implementation.go.txt studies/4115/implementation.go.txt studies/4119/implementation.go.txt studies/4125/implementation.go.txt >> "$w/preflight_test.go"
go test -v "$w/preflight_test.go" -run '^TestCompositeViewPreflight4125$' > studies/4125/out/preflight.txt 2> studies/4125/out/preflight-error.txt || { rc=$?;echo "$rc" > studies/4125/out/preflight.exit;exit "$rc"; };echo 0 > studies/4125/out/preflight.exit
