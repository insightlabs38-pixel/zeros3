//go:build linux

package main

import (
 "bytes"
 "math/rand/v2"
 "slices"
 "testing"
 "unsafe"
)

func TestMA2201NativeIndexBudgetPressure(t *testing.T) {
 c:=&remoteReadIndexes
 old:=remoteReadIndexCacheBytes
 defer func(){remoteReadIndexCacheBytes=old;ma2186Mode.Store(0);ma2192Charge.Store(false)}()
 clearCache:=func(){c.Lock();c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0;c.Unlock()}
 defer clearCache()
 type fixture struct {path string; body *remoteBody; wire int64; want [2]remoteReadEntry}
 var fixtures []fixture
 seen:=map[string]bool{}
 for _,cohort:=range [][2]int{{24,1100000},{8,12<<20}}{
  r:=newDF22Remote(t)
  dir,_:=df22Store(t,cohort[0],cohort[1])
  st:=df23Offload(t,dir,r,"")
  defer st.Close()
  for _,p:=range st.packSnap().packs{
   b:=remoteBodyAt(p.path)
   if b==nil||b.side.ReadIndexBytes<1||seen[p.path]{continue}
   seen[p.path]=true
   ix:=b.readIndex(p.path)
   if ix==nil||len(ix.entries)<1{t.Fatal("expected verified physical index")}
   f:=fixture{path:p.path,body:b,wire:b.side.ReadIndexBytes}
   for k,j:=range [2]int{0,len(ix.entries)/2}{
    f.want[k]=ix.entries[j];f.want[k].data=bytes.Clone(f.want[k].data)
   }
   fixtures=append(fixtures,f)
  }
 }
 slices.SortFunc(fixtures,func(a,b fixture)int{if a.wire<b.wire{return -1};if a.wire>b.wire{return 1};if a.path<b.path{return -1};if a.path>b.path{return 1};return 0})
 n:=len(fixtures)
 if n<24||fixtures[n-1].wire<16<<10 {t.Fatal("expected mixed native sizes",n)}
 var all int64
 for _,f:=range fixtures{all+=f.wire}
 t.Logf("MA2201 geometry packs=%d serialized=%d small=%d large=%d",n,all,fixtures[0].wire,fixtures[n-1].wire)
 for _,shape:=range []string{"scan-reuse","skew-small","skew-large","uniform"}{
  for seed:=range 3{
   rng:=rand.New(rand.NewPCG(uint64(seed+81),2201))
   indexes:=make([]int,825)
   for j:=range indexes{
    switch shape{
    case "scan-reuse":
     if j%3==0{indexes[j]=(j/3)%n}else{indexes[j]=(j/11)%8+n-8}
    case "skew-small":
     if rng.IntN(10)<8{indexes[j]=rng.IntN(8)}else{indexes[j]=rng.IntN(n)}
    case "skew-large":
     if rng.IntN(10)<8{indexes[j]=n-8+rng.IntN(8)}else{indexes[j]=rng.IntN(n)}
    default:indexes[j]=rng.IntN(n)
    }
   }
   for _,pct:=range []int64{25,50,80}{
    for _,mode:=range []int32{0,1}{
     for _,charge:=range []bool{false,true}{
      clearCache()
      remoteReadIndexCacheBytes=all*pct/100
      ma2186Mode.Store(mode);ma2192Charge.Store(charge);ma2192Parsed.Store(0)
      var actualSum,peak int64
      for i,pos:=range indexes {
       f:=fixtures[pos]
       ix:=f.body.readIndex(f.path);if ix==nil{t.Fatal("real index read missed")}
       w:=f.want[i%2]
       g,ok:=ix.find(w.off)
       if !ok||g.kind!=w.kind||!bytes.Equal(g.data,w.data){t.Fatal("changed verified index entry")}
       var m int64
       c.Lock()
       for _,v:=range c.m{
        m+=int64(cap(v.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))+int64(cap(v.starts))*4
        if charge{
         m+=v.bytes-int64(cap(v.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))-int64(cap(v.starts))*4
        }else{m+=v.bytes}
       }
       if charge&&m!=c.used{t.Error("backing accounting disagreement",m,c.used)}
       c.Unlock()
       actualSum+=m;peak=max(peak,m)
      }
      t.Logf("MA2201 row shape=%s seed=%d mode=%d charge=%t pct=%d cap=%d reads=%d parses=%d peak_backing=%d sum_backing=%d",shape,seed,mode,charge,pct,remoteReadIndexCacheBytes,len(indexes),ma2192Parsed.Load(),peak,actualSum)
     }
    }
   }
  }
 }
}
