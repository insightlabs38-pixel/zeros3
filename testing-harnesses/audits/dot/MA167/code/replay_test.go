package main

import (
 "encoding/hex"
 "fmt"
 "math/rand"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA167RecipeReplay(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,c:=range []struct{label string;recipe,n int;overlap bool}{
  {"single",1,2400,false},{"rotate12",12,2400,true},{"rotate32",32,2400,false},{"unique32",32,32,false},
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
   modes:=[]uint32{0,1|(8<<8),1|(16<<8),1|(48<<8),2,4,4|1|(16<<8)}
   for rep:=range 9{
    for j:=range modes{
     mode:=modes[(rep+j)%len(modes)]
     partMode167.Store(mode);runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a);reads:=partPageReads167.Load()
     t0:=time.Now()
     view,e:=OpenStoreShared(root)
     elapsed:=time.Since(t0)
     calls:=partPageReads167.Load()-reads
     runtime.ReadMemStats(&b)
     if e!=nil{t.Fatal(e)}
     parts,e:=view.ListParts(bucket,"target",id);if e!=nil||len(parts)!=9{t.Fatal(e,len(parts))}
     for i,x:=range parts{
      last:=i+(c.n-1-i)/9*9
      want:=pool[last%c.recipe]
      if x.partNumber!=i+1||x.size!=want.size||!slices.Equal(x.chunks,want.chunks){t.Fatal("changed replay")}
     }
     if e=view.Close();e!=nil{t.Fatal(e)}
     fmt.Printf("MA167OPEN %s %d %d %d %d %d %d\n",c.label,rep,mode,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,calls)
    }
   }
   partMode167.Store(0)
  })
 }
}
