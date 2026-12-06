package main

import (
 "bytes"
 "io"
 "math/rand"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "slices"
 "strings"
 "testing"
)
func TestMA168SignedMixedFence(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 root:=t.TempDir()
 s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 const bucket,key="codec-gate","multipart"
 srv,signer:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(srv);defer ts.Close()
 if e=doCreateBucket(t,ts.Client(),ts.URL,signer,bucket);e!=nil{t.Fatal(e)}
 id:=doCreateMultipartUpload(t,ts.Client(),ts.URL,signer,bucket,key)
 input:=[][]byte{body168("random",0),body168("repeated",1),body168("random",2)}
 parts:=make([]completedPartXML,0,len(input))
 for i,b:=range input{
  if i==1{if e=s.enablePartRefs168();e!=nil{t.Fatal(e)}}
  if i==2{if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}}
  tag,status,msg:=doUploadPart(t,ts.Client(),ts.URL,signer,bucket,key,id,i+1,b)
  if status!=http.StatusOK{t.Fatalf("upload %d: %d %s",i,status,msg)}
  parts=append(parts,completedPartXML{PartNumber:i+1,ETag:tag})
 }
 ts.Close()
 if e=s.Close();e!=nil{t.Fatal(e)}
 if old:=os.Getenv("MA168_OLD");old!=""{
  out,e:=exec.Command(old,"stats","-store",root).CombinedOutput()
  if e==nil||!bytes.Contains(out,[]byte(partRefsFeature168)){t.Fatalf("old reader did not refuse at fence: %v %s",e,out)}
  t.Logf("old executable refused %s",partRefsFeature168)
 }else{t.Log("old executable not supplied")}
 s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
 if s.writePartRefs168{t.Fatal("read fence enabled the nondefault writer")}
 snap,e:=s.ListParts(bucket,key,id);if e!=nil||len(snap)!=3{t.Fatal(e)}
 if snap[0].pages!=""||snap[1].pages!=""||snap[2].pages==""{t.Fatal("did not recover three intended record forms")}
 after:=s.formatSnapshot()
 if !slices.Contains(after.Features,partRefsFeature168)||!slices.Contains(after.Features,journalPartPagesFeature){t.Fatal("missing page or part fence")}
 srv,signer=newTestServerAndSignerFor(t,s)
 second:=httptest.NewServer(srv);defer second.Close()
 lp,status:=doListPartsQuery(t,second.Client(),second.URL,signer,bucket,key,id,"max-parts=2")
 if status!=http.StatusOK||len(lp.Part)!=2||lp.NextPartNumberMarker!=2||!lp.IsTruncated{t.Fatal("signed cursor")}
 got,status,msg:=doCompleteMultipartUpload(t,second.Client(),second.URL,signer,bucket,key,id,parts)
 if status!=http.StatusOK||got==nil||got.ETag!=`"`+manualMultipartETag(input)+`"`{t.Fatalf("completion %d %s",status,msg)}
 response:=doSignedRequest(t,second.Client(),second.URL,signer,http.MethodGet,"/"+bucket+"/"+key,nil,nil)
 body,e:=io.ReadAll(response.Body);response.Body.Close()
 if e!=nil||response.StatusCode!=http.StatusOK||!bytes.Equal(body,bytes.Join(input,nil)){t.Fatal("signed readback mismatch",e)}
}

func TestMA168RecordRoundtripBounds(t *testing.T){
 rng:=rand.New(rand.NewSource(7168))
 for _,n:=range []int{1,5,8,64,193,900,8193}{
  for _,repeat:=range []bool{false,true}{
   var p journalUploadPartPayload
   p.UploadID="uuid";p.PartNumber=1;p.ETag="fixture"
   p.Proof=&multipartPartProof{Part:strings.Repeat("b",64),Aligned:true}
   one:=strings.Repeat("a",64)
   for i:=0;i<n;i++{
    h:=one;length:=int64(52031)
    if !repeat{d:=make([]byte,32);_,_=rng.Read(d);h=fmtHex168(d);length+=int64(i%8355)}
    p.Size+=length
    p.Chunks=append(p.Chunks,chunkRef{SHA256:h,Length:length})
   }
   legacy,e:=encodeUploadPartPayload(p);if e!=nil{t.Fatal(e)}
   native,_,ok:=encodePart168(p,true)
   if !ok||len(native)>=len(legacy){t.Fatal("compact sizing gate")}
   got,e:=decodePart168(native);if e!=nil{t.Fatal(e)}
   if !slices.Equal(got.Chunks,p.Chunks)||got.Size!=p.Size||got.ETag!=p.ETag||got.UploadID!=p.UploadID||got.PartNumber!=p.PartNumber||*got.Proof!=*p.Proof{
    t.Fatal("roundtrip lost metadata")
   }
  }
 }
}
func fmtHex168(b []byte)string{
 const c="0123456789abcdef"
 s:=make([]byte,len(b)*2)
 for i,v:=range b{s[2*i],s[2*i+1]=c[v>>4],c[v&15]}
 return string(s)
}
