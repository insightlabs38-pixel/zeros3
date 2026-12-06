package main

import (
 "fmt"
 "math/rand"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA167ColdNoReuse(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}
 const bucket,key="no-reuse","same-upload"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
 var snapshot [][]chunkRef
 rng:=rand.New(rand.NewSource(9047231))
 for i:=range 28 {
  b:=make([]byte,12<<20);_,_=rng.Read(b)
  if _,e=s.UploadPart(bucket,key,id,i+1,b);e!=nil{t.Fatal(e)}
  row,e:=s.ListParts(bucket,key,id);if e!=nil||len(row)!=i+1{t.Fatal(e)}
  if len(row[i].chunks)<journalPartPageMin{t.Fatal("needed actual recipe sidecars")}
  snapshot=append(snapshot,row[i].chunks)
 }
 if e=s.Close();e!=nil{t.Fatal(e)}
 for i:=range 12 {
  for j:=range 2{
   mode:=uint32(0)
   if (i+i/2+j)%2!=0{mode=4|1|(48<<8)}
   partMode167.Store(mode);runtime.GC()
   before:=partPageReads167.Load()
   var a,b runtime.MemStats;runtime.ReadMemStats(&a)
   now:=time.Now();v,e:=OpenStoreShared(root);ns:=time.Since(now).Nanoseconds()
   runtime.ReadMemStats(&b)
   if e!=nil{t.Fatal(e)}
   p,e:=v.ListParts(bucket,key,id);if e!=nil||len(p)!=len(snapshot){t.Fatal(e)}
   for k,x:=range p{if !slices.Equal(x.chunks,snapshot[k]){t.Fatal("cold replay changed refs")}}
   if e=v.Close();e!=nil{t.Fatal(e)}
   fmt.Printf("MA167COLD %d %d %d %d %d\n",i,mode,ns,b.TotalAlloc-a.TotalAlloc,partPageReads167.Load()-before)
  }
 }
}
