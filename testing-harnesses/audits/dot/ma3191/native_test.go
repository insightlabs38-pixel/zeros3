package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "sort"
 "strings"
 "testing"
 "time"
)
func ma3191Read(t *testing.T,path string)map[string][]byte{
 t.Helper()
 f,e:=os.Open(path);mustOK(t,e);defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e);defer gz.Close()
 tarR:=tar.NewReader(gz)
 m:=map[string][]byte{}
 for{
  h,e:=tarR.Next();if e==io.EOF{break};mustOK(t,e)
  if (h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA)||h.Size<64<<10||h.Size>256<<10{continue}
  _,p,ok:=strings.Cut(h.Name,"/");if !ok{continue}
  b,e:=io.ReadAll(tarR);mustOK(t,e)
  if int64(len(b))!=h.Size{t.Fatal("partial member",p)}
  m[p]=b
 }
 return m
}
func TestMA3191WarmGraph(t *testing.T){
 parent:=os.Getenv("MA3191_ROOT")
 for _,f:=range []struct{name,a,b string}{
  {"curl","lr735/fixture/curl-8.23.0.tar.gz","lr735/fixture/curl-8.24.0.tar.gz"},
  {"libarchive","lr803/fixture/libarchive-3.8.8.tar.gz","lr803/fixture/libarchive-3.8.9.tar.gz"},
 }{
  t.Run(f.name,func(t *testing.T){
   a,b:=ma3191Read(t,filepath.Join(parent,f.a)),ma3191Read(t,filepath.Join(parent,f.b))
   var names []string
   for n,x:=range a{if y,ok:=b[n];ok&&!bytes.Equal(x,y){names=append(names,n)}}
   sort.Strings(names)
   if len(names)<4{t.Fatal("too few changed real pairs",len(names))}
   names=names[:min(8,len(names))]
   l:=newAuthLab(t)
   for i,n:=range names{
    key:=fmt.Sprintf("source-%02d",i)
    l.put(key,a[n]);l.put(key,b[n])
    t.Logf("MA3191 corpus=%s member=%s previous=%x current=%x",f.name,n,sha256.Sum256(a[n]),sha256.Sum256(b[n]))
   }
   l.reclaim()
   p:=OptimizePolicy{}
   cold:=df24Graph(t,l.s,p);want:=df24Sig(cold)
   if cold.pc==nil||cold.pc.st.Written==0{t.Fatal("cache did not prime")}
   for round:=0;round<4;round++{
    order:=[]int{0,1};if round%2==1{order=[]int{1,0}}
    for _,arm:=range order{
     ma3191CachedReader.Store(arm==1)
     ma3191ReadReused.Store(0)
     runtime.GC()
     var m0,m1 runtime.MemStats; runtime.ReadMemStats(&m0)
     start:=time.Now();cpu:=fb13CPU()
     g:=df24Graph(t,l.s,p)
     dur:=time.Since(start);used:=fb13CPU()-cpu
     runtime.ReadMemStats(&m1)
     st:=g.pc.st
     if want!=df24Sig(g)||st.Corrupt!=0||st.OptionHits==0||st.OptionMisses!=0||g.encs!=0{t.Fatal("cache path or output differed",g.encs,st)}
     if arm==1&&ma3191ReadReused.Load()==0{t.Fatal("pooled arm never reused")}
     t.Logf("MA3191_RESULT corpus=%s round=%d arm=%d alloc=%d ns=%d cpu=%d feature=%d options=%d estimate=%d layouts=%d recycled=%d exact=%x",f.name,round,arm,m1.TotalAlloc-m0.TotalAlloc,dur.Nanoseconds(),used.Nanoseconds(),st.FeatureHits,st.OptionHits,st.EstimateHits,st.LayoutHits,ma3191ReadReused.Load(),want)
    }
   }
   ma3191CachedReader.Store(false)
   l.exact("warm archive graph")
  })
 }
}
func TestMA3191StandardWarmCache(t *testing.T){
 ma3191CachedReader.Store(true)
 defer ma3191CachedReader.Store(false)
 t.Run("Exact",TestDF24PlanCacheExact)
 t.Run("Persistent",TestDF24PlanCacheRestart)
}
