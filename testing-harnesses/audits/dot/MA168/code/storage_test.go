package main

import (
 "bytes"
 "encoding/hex"
 "fmt"
 "math/rand"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)
func bytes168(root string)(logical,alloc int64,e error){
 p:=filepath.Join(root,"journal","visibility.log")
 st,e:=os.Stat(p);if e!=nil{return 0,0,e}
 return st.Size(),allocatedBytes(p),nil
}
func body168(shape string,k int)[]byte{
 n:=13<<20
 b:=make([]byte,n+k*783)
 src:=rand.New(rand.NewSource(int64(151857+k*717)))
 if shape=="repeated"||shape=="periodic" {
  seed:=make([]byte,128<<10);_,_=src.Read(seed)
  if shape=="periodic"{for i:=range seed{seed[i]=byte((i/71+i/992)%13)}}
  for at:=0;at<len(b);{at+=copy(b[at:],seed)}
 }else{_,_=src.Read(b)}
 return b
}
func TestMA168NativeBytesAndReplay(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,shape:=range []string{"random","repeated","periodic"}{
  for _,enabled:=range []bool{false,true}{
   t.Run(fmt.Sprintf("%s-%t",shape,enabled),func(t *testing.T){
    root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
    const bucket,key="part-records","target"
    if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
    var recipes []ingestResult
    for i:=range 4{
     src:=fmt.Sprintf("recipe-%d",i)
     id,e:=s.CreateMultipartUpload(bucket,src,"text/plain",nil);if e!=nil{t.Fatal(e)}
     if _,e=s.UploadPart(bucket,src,id,1,body168(shape,i));e!=nil{t.Fatal(e)}
     rows,e:=s.ListParts(bucket,src,id);if e!=nil||len(rows)!=1{t.Fatal(e)}
     r:=rows[0]
     g:=ingestResult{chunks:r.chunks,size:r.size}
     h,e:=hex.DecodeString(r.etag);if e!=nil{t.Fatal(e)};copy(g.etagMD5[:],h);recipes=append(recipes,g)
    }
    id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
    if enabled {if e=s.enablePartRefs168();e!=nil{t.Fatal(e)}}
    pre,preAlloc,e:=bytes168(root);if e!=nil{t.Fatal(e)}
    now:=time.Now()
    for i:=range 80{if _,e=s.commitPart(bucket,key,id,(i%8)+1,recipes[i%len(recipes)]);e!=nil{t.Fatal(e)}}
    elapsed:=time.Since(now)
    post,postAlloc,e:=bytes168(root);if e!=nil{t.Fatal(e)}
    // Maintenance must see real recipe refs from both old JSON and new records.
    _,rr,e:=s.journalRoots(0,post,0);if e!=nil{t.Fatal(e)}
    if len(rr)!=84{t.Fatal("missing native maintenance records",len(rr))}
    if e=s.Close();e!=nil{t.Fatal(e)}
    start:=time.Now();view,e:=OpenStoreShared(root);replay:=time.Since(start);if e!=nil{t.Fatal(e)}
    dst,e:=view.ListParts(bucket,key,id);if e!=nil||len(dst)!=8{t.Fatal(e)}
    for n,p:=range dst{if !slices.Equal(p.chunks,recipes[n%len(recipes)].chunks)||p.size!=recipes[n%len(recipes)].size{t.Fatal("changed replay refs")}}
    format:=view.formatSnapshot()
    if slices.Contains(format.Features,partRefsFeature168)!=enabled{t.Fatal("wrong format fence")}
    if e=view.Close();e!=nil{t.Fatal(e)}
    raw,e:=os.ReadFile(filepath.Join(root,"journal","visibility.log"));if e!=nil{t.Fatal(e)}
    counts:=[2]int{}
    _,pos,e:=journalGroupHeader(bytes.NewReader(raw));if e!=nil{t.Fatal(e)}
    for pos.end<int64(len(raw)){
     k,n,ok:=journalGroupGeometry(raw[pos.end:],pos);if !ok{t.Fatal("bad native envelope")}
     g:=raw[pos.end:pos.end+int64(k)]
     next,ok:=journalCheckGroup(g,pos,n);if !ok{t.Fatal("bad journal digest")}
     if pos.end>=pre{
      if !journalGroupFrames(g[journalGroupBegin:k-journalGroupFooter],pos.sequence+1,n,func(r journalRecord){
       if r.recType==recordTypeUploadPart&&bytes.HasPrefix(r.payload,[]byte(partRefsMagic168)){
        counts[r.payload[4]]++
       }
      }){t.Fatal("bad native records")}
     }
     pos=next
    }
    if enabled&&counts[0]+counts[1]!=80||!enabled&&counts[0]+counts[1]!=0{t.Fatal("unexpected compact records",counts)}
    fmt.Printf("MA168DISK %s %t %d %d %d %d %d %d\n",shape,enabled,post-pre,postAlloc-preAlloc,elapsed.Nanoseconds(),replay.Nanoseconds(),counts[0],counts[1])
   })
  }
 }
}
