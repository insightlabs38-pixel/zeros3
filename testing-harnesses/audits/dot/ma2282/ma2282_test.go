//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "maps"
 "runtime"
 "slices"
 "syscall"
 "testing"
)

func ma2282CPU() int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2282NativeRebalanceLooseCensus(t *testing.T){
 g1CDCSpecific(t,"layout")
 useLooseLayout(t,"exercise physical loose-chunk inventory")
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 for i:=range 4096{
  d:=b4Body(2282000+i,4096+i%4096)
  _,e=s.PutObject("b",fmt.Sprintf("key/%04d",i),d,"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 rr,e:=s.computeReachability(false);mustOK(t,e)
 if !rr.OK(){t.Fatal("native namespace not complete")}
 dense:=rr.live()
 sparse:=map[string]bool{}
 for k,v:=range dense {if sum,ok:=hexDigest(k);v&&ok&&sum[0]&15==0{sparse[k]=true}}
 for _,tc:=range []struct{name string; refs map[string]bool;low,high int}{
  {"all-live",dense,4000,7000},{"selected-live",sparse,150,500},
 }{
  t.Run(tc.name,func(t *testing.T){
   ref:=newDigestTable(len(tc.refs))
   for k,v:=range tc.refs{
    if d,ok:=hexDigest(k);ok&&v{ref.put(d,0)}
   }
   var base map[[32]byte]int64
   for rep:=range 9{
    for arm:=range 3{
     mode:=(rep+arm)%3
     runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     now:=ma2282CPU()
     var got map[[32]byte]int64
     if mode==1{got,e=s.ma2282BinaryCensus(ref)}else{got,e=s.ma2279ScanLooseLive(tc.refs)}
     mustOK(t,e);cpu:=ma2282CPU()-now;runtime.ReadMemStats(&after)
     if rep==0&&arm==0{base=got}
     if !maps.Equal(base,got)||len(got)<tc.low||len(got)>tc.high{t.Fatal("native census identity or count changed",tc.name,rep,mode,len(got))}
     keys:=slices.SortedFunc(maps.Keys(got),func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
     hash:=sha256.New()
     for _,d:=range keys{hash.Write(fmt.Append(nil,d,got[d]))}
     t.Logf("MA2282 row lane=%s rep=%d mode=%d files=%d cpu=%d alloc=%d allocs=%d digest=%x",tc.name,rep,mode,len(got),cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,hash.Sum(nil))
    }
   }
  })
 }
}
