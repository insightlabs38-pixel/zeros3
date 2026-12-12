package main

import (
 "fmt"
 "bytes"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestMA1750AuthorityAvailabilityDoesNotNeedInventory(t *testing.T) {
 g1CDCSpecific(t,"cdcbaseline")
 defer func(){ma1750ClosureOnly=false}()
 for _,n:=range []int{0,192}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   l:=b5Family(t);defer l.close()
   s:=l.s
   dataset,e:=os.ReadFile("../tmp/rev0-file0");mustOK(t,e)
   for i:=range n{
    name:=fmt.Sprintf("pin-%03d",i)
    off:=i*25109%(len(dataset)-(512<<10))
    l.put(name,dataset[off:off+(512<<10)])
    _,m,e:=s.HeadObject("b",name);mustOK(t,e)
    d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:name}))
   }
   m:=l.man("k/v0")
   for pair:=range 7{for step:=range 2{
    arm:=(pair+step)%2;ma1750ClosureOnly=arm==1
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);ts:=time.Now()
    for range 12{
     ok,e:=s.authAvailable(m);mustOK(t,e)
     if !ok{t.Fatal("fixture had no authoritative body")}
    }
    ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
    _,_,e:=s.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:"k/v0",DstBucket:"b",DstKey:"verified-copy"});mustOK(t,e)
    want:=l.want["k/v0"]
    got:=l.read("verified-copy",byteRange{0,int64(len(want))-1})
    if !bytes.Equal(got,want){t.Fatal("ordinary copy differs")}
    t.Logf("MA1750 row pins=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d",n,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
   }}
  })
 }
}
