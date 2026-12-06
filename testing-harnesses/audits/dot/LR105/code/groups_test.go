package main

import (
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/rand"
 "os"
 "path/filepath"
 "slices"
 "sync"
 "testing"
)
func trace105(t *testing.T,root string,cut int64)(frames,partCounts []int, refs [][]chunkRef){
 f,e:=os.Open(filepath.Join(root,"journal","visibility.log"));if e!=nil{t.Fatal(e)};defer f.Close()
 stat,e:=f.Stat();if e!=nil{t.Fatal(e)}
 _,pos,e:=journalGroupHeader(f);if e!=nil{t.Fatal(e)}
 var header [journalGroupBegin]byte
 for pos.end<stat.Size() {
  if _,e=f.ReadAt(header[:],pos.end);e!=nil{t.Fatal(e)}
  size,count,ok:=journalGroupGeometry(header[:],pos);if !ok{t.Fatal("invalid native group geometry")}
  b:=make([]byte,size)
  if _,e=f.ReadAt(b,pos.end);e!=nil{t.Fatal(e)}
  next,ok:=journalCheckGroup(b,pos,count);if !ok{t.Fatal("invalid native envelope")}
  if pos.end>=cut {
   part:=0
   if !journalGroupFrames(b[journalGroupBegin:size-journalGroupFooter],pos.sequence+1,count,func(r journalRecord){
    if r.recType!=recordTypeUploadPart{return}
    var p journalUploadPartPayload
    if e:=json.Unmarshal(r.payload,&p);e!=nil{t.Fatal(e)}
    if len(p.Chunks)==0||p.Pages!=""{t.Fatal("need real inline reference list")}
    refs=append(refs,p.Chunks)
    part++
   }){t.Fatal("invalid native frames")}
   frames=append(frames,count);partCounts=append(partCounts,part)
  }
  pos=next
 }
 return
}
func TestLR105NativeDurabilityGroups(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,c:=range []struct{lane string;writers int}{{"parts",1},{"parts",8},{"parts",32},{"puts",32},{"mixed",32}}{
  t.Run(fmt.Sprintf("%s-%d",c.lane,c.writers),func(t *testing.T){
   root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
   const bucket="group-layout"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   const recipes=6
   pool:=make([]ingestResult,recipes)
   for r:=range recipes{
    id,e:=s.CreateMultipartUpload(bucket,fmt.Sprintf("recipe-%d",r),"text/plain",nil);if e!=nil{t.Fatal(e)}
    b:=make([]byte,11<<20)
    _,_=rand.New(rand.NewSource(int64(770521+r))).Read(b)
    if _,e=s.UploadPart(bucket,fmt.Sprintf("recipe-%d",r),id,1,b);e!=nil{t.Fatal(e)}
    p,e:=s.ListParts(bucket,fmt.Sprintf("recipe-%d",r),id);if e!=nil||len(p)!=1{t.Fatal(e)}
    et,e:=hex.DecodeString(p[0].etag);if e!=nil{t.Fatal(e)}
    pool[r]=ingestResult{chunks:p[0].chunks,size:p[0].size};copy(pool[r].etagMD5[:],et)
   }
   id,e:=s.CreateMultipartUpload(bucket,"target","text/plain",nil);if e!=nil{t.Fatal(e)}
   before,e:=os.Stat(filepath.Join(root,"journal","visibility.log"));if e!=nil{t.Fatal(e)}
   var wg sync.WaitGroup
   errs:=make([]error,c.writers)
   start:=make(chan struct{})
   const n=192
   for w:=range c.writers{
    wg.Go(func(){
     <-start
     for i:=w;i<n;i+=c.writers{
      var e error
      if c.lane=="parts"||(c.lane=="mixed"&&i%2==0){
       _,e=s.commitPart(bucket,"target",id,i+1,pool[i%recipes])
      }else{
       _,e=s.PutObject(bucket,fmt.Sprintf("object-%04d",i),[]byte(fmt.Sprintf("body-%03d",i%17)),"text/plain",nil)
      }
      if e!=nil{errs[w]=e;return}
     }
    })
   }
   close(start);wg.Wait()
   for _,e:=range errs{if e!=nil{t.Fatal(e)}}
   if e=s.Close();e!=nil{t.Fatal(e)}
   widths,pc,refs:=trace105(t,root,before.Size())
   sum,multiple,maxParts:=0,0,0
   hist:=map[int]int{}
   for i,w:=range widths{sum+=w;hist[w]++;if pc[i]>1{multiple++};maxParts=max(maxParts,pc[i])}
   if sum!=n{t.Fatalf("expected %d records, got %d",n,sum)}
   fmt.Printf("LR105GROUP %s %d %d %v %d %d %d\n",c.lane,c.writers,len(widths),hist,len(refs),multiple,maxParts)
   if len(refs)==0{return}
   tuples:=copyRefs104(t,refs)
   from:=0
   bytesGroup:=0
   for _,k:=range pc{
    if k==0{continue}
    enc:=coded104(t,tuples[from:from+k],k)
    compareRefs104(t,uncoded104(t,enc),refs[from:from+k])
    bytesGroup+=len(enc)
    from+=k
   }
   for _,window:=range []int{1,8,32,96}{
    enc:=coded104(t,tuples,window)
    compareRefs104(t,uncoded104(t,enc),refs)
    fmt.Printf("LR105DICT %s %d %d %d %d\n",c.lane,c.writers,window,bytesGroup,len(enc))
   }
   view,e:=OpenStoreShared(root);if e!=nil{t.Fatal(e)};defer view.Close()
   got,e:=view.ListParts(bucket,"target",id);if e!=nil||len(got)!=len(refs){t.Fatal(e,len(got),len(refs))}
   for _,x:=range got{if !slices.Equal(x.chunks,pool[(x.partNumber-1)%recipes].chunks){t.Fatal("changed captured recipe")}}
  })
 }
}
