package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "runtime"
 "slices"
 "time"
)

type digest = [32]byte
type directory [257]uint32

func digestOf(i uint64) digest {
 var b [16]byte
 copy(b[:8], "inv-v1:")
 binary.LittleEndian.PutUint64(b[8:],i)
 return sha256.Sum256(b[:])
}
func cmp(a,b digest) int { return bytes.Compare(a[:],b[:]) }
func binaryHas(a []digest,q digest) bool { _,ok:=slices.BinarySearchFunc(a,q,cmp);return ok }
func build(a []digest) directory {
 var ret directory
 n:=0
 for i:=0;i<=256;i++ {
  for n<len(a)&&int(a[n][0])<i {n++}
  ret[i]=uint32(n)
 }
 return ret
}
func (d *directory) has(a []digest,q digest)bool{
 i:=int(q[0]);return binaryHas(a[d[i]:d[i+1]],q)
}
func main() {
 const quota=1<<16
 for _,n:=range []int{128,2048,32768,1<<19} {
  a:=make([]digest,n)
  for i:=range a {a[i]=digestOf(uint64(i))}
  slices.SortFunc(a,cmp)
  for _,pct:=range []int{0,50,100} {
   q:=make([]digest,quota)
   for i:=range q{
    x:=uint64(i)*0x9e3779b97f4a7c15
    j:=int(x>>32)%n
    if i%100>=pct{j+=n}
    q[i]=digestOf(uint64(j))
   }
   baseline:=0
   for _,v:=range q{if binaryHas(a,v){baseline++}}
   for pair:=range 9{for step:=range 3{
    arm:=(pair+step)%3
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before);start:=time.Now()
    var budget directory
    var membership map[digest]struct{}
    switch arm {
    case 0:
     membership=make(map[digest]struct{},n)
     for _,v:=range a {membership[v]=struct{}{}}
    case 2:
     budget=build(a)
    }
    buildNS:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&after)
    num:=0; start=time.Now()
    switch arm{
    case 0:
     for _,v:=range q {if _,ok:=membership[v];ok{num++}}
    case 1:
     for _,v:=range q {if binaryHas(a,v){num++}}
    case 2:
     for _,v:=range q {if budget.has(a,v){num++}}
    }
    lookupNS:=time.Since(start).Nanoseconds()
    if num!=baseline{panic("matched count differs")}
    // Check every exact answer outside the timer, including actual negatives.
    for _,v:=range q{
     yes:=binaryHas(a,v)
     if arm==0{if _,ok:=membership[v];ok!=yes{panic("map answer differs")}}
     if arm==2 && budget.has(a,v)!=yes{panic("directory answer differs")}
    }
    fmt.Printf("LR582 row count=%d hitpct=%d pair=%d arm=%d build_ns=%d lookup_ns=%d build_alloc=%d exact=%d hits=%d\n",n,pct,pair,arm,buildNS,lookupNS,after.TotalAlloc-before.TotalAlloc,len(q),num)
   }}
  }
 }
}
