package main

import (
 "encoding/hex"
 "fmt"
 "math/rand"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)
func TestMA167ConcurrentReplay(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,c:=range []struct{label string;recipe,n int;overlap bool}{
  {"rotate32",32,1800,false},
 }{
  t.Run(c.label,func(t *testing.T){
   root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
   if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}
   const bucket="replay-pages"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   base:=make([]byte,11<<20);_,_=rand.New(rand.NewSource(76167)).Read(base)
   pool:=make([]ingestResult,c.recipe)
   for i:=range c.recipe{
    key:=fmt.Sprintf("seed-%02d",i)
    id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
    b:=slices.Clone(base)
    if i>0 {
     pos:=0
     if c.overlap {pos=len(b)-492233}
     _,_=rand.New(rand.NewSource(int64(85211+i))).Read(b[pos:])
    }
    if _,e=s.UploadPart(bucket,key,id,1,b);e!=nil{t.Fatal(e)}
    p,e:=s.ListParts(bucket,key,id);if e!=nil||len(p)!=1{t.Fatal(e)}
    if len(p[0].chunks)<journalPartPageMin{t.Fatal("fixture needs native page layout")}
    md,e:=hex.DecodeString(p[0].etag);if e!=nil{t.Fatal(e)}
    pool[i]=ingestResult{size:p[0].size,chunks:p[0].chunks};copy(pool[i].etagMD5[:],md)
   }
   id,e:=s.CreateMultipartUpload(bucket,"target","text/plain",nil);if e!=nil{t.Fatal(e)}
   for i:=range c.n{
    if _,e=s.commitPart(bucket,"target",id,i%9+1,pool[i%c.recipe]);e!=nil{t.Fatal(e)}
   }
   s.sealSegments()
   if e=s.Close();e!=nil{t.Fatal(e)}
   for _,clients:=range []int{4,8}{
    for rep:=range 4{
     for j:=range 2{
      mode:=uint32(0);if (rep+j)%2==1{mode=4|1|(48<<8)}
      partMode167.Store(mode);runtime.GC()
      var a,b runtime.MemStats;runtime.ReadMemStats(&a);before:=partPageReads167.Load()
      start:=make(chan struct{})
      errs:=make([]error,clients)
      var wg sync.WaitGroup
      for k:=range clients {
       wg.Go(func(){
        <-start
        v,e:=OpenStoreShared(root);if e!=nil{errs[k]=e;return};defer v.Close()
        parts,e:=v.ListParts(bucket,"target",id)
        if e!=nil||len(parts)!=9{errs[k]=fmt.Errorf("bad page: %d %v",len(parts),e);return}
        for i,x:=range parts{
         last:=i+(c.n-1-i)/9*9
         want:=pool[last%c.recipe]
         if x.partNumber!=i+1||x.size!=want.size||!slices.Equal(x.chunks,want.chunks){errs[k]=fmt.Errorf("wrong replay %d",i);return}
        }
       })
      }
      now:=time.Now();close(start);wg.Wait();elapsed:=time.Since(now).Nanoseconds();runtime.ReadMemStats(&b)
      for _,e:=range errs{if e!=nil{t.Fatal(e)}}
      fmt.Printf("MA167BURST %d %d %d %d %d %d\n",clients,rep,mode,elapsed,b.TotalAlloc-a.TotalAlloc,partPageReads167.Load()-before)
     }
    }
   }
   partMode167.Store(0)
  })
 }
}
