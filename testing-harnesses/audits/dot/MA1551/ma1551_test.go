package main

import (
 "bytes"
 "cmp"
 "compress/gzip"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "slices"
 "testing"
 "time"
 "runtime"
)

func TestMA1551ExactRemotePrefetchPlan(t *testing.T){
 g1CDCSpecific(t,"layout")
 root:=os.Getenv("MA1551_WORKSPACE")
 f,e:=os.Open(filepath.Join(root,"lr430/inputs/nginx-1.28.0.tar.gz"));mustOK(t,e)
 defer f.Close()
 g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close()
 release,e:=io.ReadAll(g);mustOK(t,e)
 bodies:=map[string][]byte{"release":release,"repeated":bytes.Repeat(b5Text(1551,384<<10),22)}
 dir:=df23Native(t,bodies)
 s:=df23Offload(t,dir,newDF22Remote(t),"")
 defer s.Close()
 defer func(){ma1551Observe=nil;ma1551Skip=false;ma1551Fold=false}()
 for _,key:=range []string{"release","repeated"}{
  o,sm,e:=s.headServed("b",key);mustOK(t,e)
  for _,span:=range []string{"wide","middle"}{
   rangeOf:=byteRange{0,o.size-1}
   if span=="middle"{rangeOf=byteRange{1317,1317+124336-1}}
   var expected map[string][][2]int64
   var expAhead [2]int
   for pair:=range 4{for j:=range 4{
    arm:=(pair+j)%4
    ma1551Skip,ma1551Fold=arm&1!=0,arm&2!=0
    var normalized map[string][][2]int64
    var ris [2]int
    ma1551Observe=func(b *remoteBody,in [][2]int64){
     if normalized==nil{normalized=make(map[string][][2]int64)}
     rs:=slices.Clone(in)
     slices.SortFunc(rs,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
     out:=[] [2]int64{}
     for i,r:=range rs {
      if i==0||r[0]>out[len(out)-1][1]+remoteGapBytes{out=append(out,r)}else{last:=&out[len(out)-1];last[1]=max(last[1],r[1])}
     }
     normalized[b.side.ID]=out
     ris[0]+=len(in);ris[1]+=len(out)
    }
    m:=s.newServedReader(sm,rangeOf)
    m.pr=newPackRunReader(s.packSnap(),s.packTrace,&s.fds)
    m.prefetchRemote(m.idx);m.close()
    seenAhead:=[2]int{m.ahead,m.aheadMid}
    if len(normalized)==0||ris[0]==0{t.Fatal("fixture did not exercise remote planning",key,span)}
    if expected==nil{expected,expAhead=normalized,seenAhead}
    if !reflect.DeepEqual(expected,normalized)||seenAhead!=expAhead{t.Fatal("prefetch ranges changed",key,span,arm)}
    ma1551Lookups=0
    ma1551Observe=func(*remoteBody,[][2]int64){}
    var pre,post runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&pre)
    st:=time.Now()
    for i:=range 512{
     _=i
     m:=s.newServedReader(sm,rangeOf)
    m.pr=newPackRunReader(s.packSnap(),s.packTrace,&s.fds)
     m.prefetchRemote(m.idx)
     m.close()
    }
    wall:=time.Since(st);runtime.ReadMemStats(&post)
    t.Logf("MA1551 exact fixture=%s-%s pair=%d arm=%d lookups=%d ranges=%d merged=%d wall_ns=%d heap_bytes=%d",key,span,pair,arm,ma1551Lookups,ris[0],ris[1],wall.Nanoseconds(),post.TotalAlloc-pre.TotalAlloc)
   }}
  }
 }
}
