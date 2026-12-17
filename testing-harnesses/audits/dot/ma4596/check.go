package main

import (
 "bytes"
 "fmt"
 "runtime"
 "slices"
 "strings"
 "testing"
 "time"
)

func insertRoot4596(old []remoteRootRef, i int, ref remoteRootRef) []remoteRootRef{
 out:=make([]remoteRootRef,len(old)+1)
 copy(out,old[:i])
 out[i]=ref
 copy(out[i+1:],old[i:])
 return out
}
func removeRoot4596(old []remoteRootRef,i int)[]remoteRootRef{
 out:=make([]remoteRootRef,len(old)-1)
 copy(out,old[:i])
 copy(out[i:],old[i+1:])
 return out
}

func TestMA4596RegistryWriteSlice(t *testing.T){
 id:=func(n int)string{return fmt.Sprintf("20261216-120000-%016x",n)}
 digest:=strings.Repeat("c",64)
 newRef:=func(n int)remoteRootRef{
  return remoteRootRef{ID:id(n),ManifestSHA256:digest,ManifestBytes:120,InventorySHA256:digest,
   Objects:1,ObjectBytes:29,Created:"2026-12-16T12:00:00Z",Source:"store"}
 }
 for _,n:=range []int{64,4096,8192,32768}{
  g:=&remoteRegistry{Format:remoteRegistryVersion,Repository:strings.Repeat("a",32),StoreID:"local-fixture",
   Bucket:"remote",Generation:1,OwnerEpoch:1,Instance:strings.Repeat("b",32),
   Roots:make([]remoteRootRef,n),Released:[]remoteReleased{}}
  for i:=range g.Roots{g.Roots[i]=newRef(2*i+2)}
  old:=slices.Clone(g.Roots)
  before,e:=g.encode();if e!=nil{t.Fatal(e)}
  stockAdd:=func(i int,r remoteRootRef)[]remoteRootRef{return slices.Insert(slices.Clone(g.Roots),i,r)}
  stockDel:=func(i int)[]remoteRootRef{return slices.Delete(slices.Clone(g.Roots),i,i+1)}
  for _,i:=range []int{0,n/2,n-1,n}{
   r:=newRef(2*i+1)
   ref,cand:=stockAdd(i,r),insertRoot4596(g.Roots,i,r)
   if !slices.Equal(ref,cand){t.Fatal("insert differs",n,i)}
   if i<n && !slices.Equal(stockDel(i),removeRoot4596(g.Roots,i)){t.Fatal("delete differs",n,i)}
   a,b:=g.next(g.Sum),g.next(g.Sum)
   a.Roots,b.Roots=ref,cand
   a.Updated,b.Updated="2026-12-17T00:00:00Z","2026-12-17T00:00:00Z"
   x,e:=a.encode();if e!=nil{t.Fatal(e)}
   y,e:=b.encode();if e!=nil||!bytes.Equal(x,y){t.Fatal("sealed insert differs",n,i,e)}
  }
  see,e:=g.encode();if e!=nil||!bytes.Equal(see,before)||!slices.Equal(old,g.Roots){t.Fatal("previous generation mutated")}
  for _,op:=range []string{"insert","remove"}{
   for arm:=0;arm<2;arm++{
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    start:=time.Now()
    var out []remoteRootRef
    for j:=0;j<16;j++{
     i:=(j*31337)%n
     if op=="insert" {
      ref:=newRef(i*2+1)
      if arm==0 {out=stockAdd(i,ref)}else{out=insertRoot4596(g.Roots,i,ref)}
     }else if arm==0{out=stockDel(i)}else{out=removeRoot4596(g.Roots,i)}
    }
    took:=time.Since(start);runtime.ReadMemStats(&b)
    t.Logf("MA4596 roots=%d op=%s one_copy=%t bytes_per=%d ns_per=%d",n,op,arm==1,(b.TotalAlloc-a.TotalAlloc)/16,took.Nanoseconds()/16)
    runtime.KeepAlive(out)
   }
  }
 }
}
