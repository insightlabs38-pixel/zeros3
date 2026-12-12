package main

import (
 "bytes"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

// Measure live heap of several real public Store instances rather than
// charging the two history allocations to the configured program limit.
func TestMA2103ActualStoreOpenHistory(t *testing.T) {
 defer ma2102Mode.Store(0)
 var roots []string
 for i:=0;i<12;i++ {
  root:=t.TempDir()
  s,e:=OpenStore(root)
  if e!=nil {t.Fatal(e)}
  if e=s.CreateBucket("b");e!=nil {t.Fatal(e)}
  s.Close()
  roots=append(roots,root)
 }
 for round:=0;round<7;round++ {
  for arm:=0;arm<3;arm++ {
   mode:=int32((arm+round)%3)
   ma2102Mode.Store(mode)
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   start:=time.Now()
   st:=make([]*Store,12)
   for i,root:=range roots {
    s,e:=OpenStore(root)
    if e!=nil {t.Fatal(e)}
    st[i]=s
    if s.xdprogs==nil {t.Fatal("expected default enabled cache")}
    if (s.xdprogs.gq==nil)!=(mode!=0)||(s.xdprogs.nq==nil)!=(mode!=0) {t.Fatal("wrong initialization path")}
   }
   open:=time.Since(start).Nanoseconds()
   runtime.GC()
   runtime.ReadMemStats(&b)
   t.Logf("MA2103 row mode=%d round=%d opened=%d heap=%d alloc=%d wall=%d",mode,round,len(st),int64(b.HeapAlloc)-int64(a.HeapAlloc),b.TotalAlloc-a.TotalAlloc,open)
   for _,s:=range st {s.Close()}
  }
 }
}

func TestMA2103ActualPinOnlyTouchesScanHistory(t *testing.T) {
 defer ma2102Mode.Store(0)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz"))
 if e!=nil || len(paths)!=4 {t.Fatal("release fixture")}
 payload,e:=os.ReadFile(paths[3])
 if e!=nil {t.Fatal(e)}
 ma2102Mode.Store(2)
 l:=newAuthLab(t)
 l.put("pin",payload)
 _,e=g1Pin(l.s,payload)
 if e!=nil {t.Fatal(e)}
 l.close()
 l.open()
 for _,off:=range []int64{0,8191,65535,250000,800000,int64(len(payload))-4096} {
  r:=l.s.openObjectReader(l.man("pin"),byteRange{off,off+4095})
  p,ok:=r.(*primedReader)
  if !ok {r.close();t.Fatal("authority path was not selected")}
  a,ok:=p.rd.(*authObjReader)
  if !ok {r.close();t.Fatal("not an authority reader")}
  if _,ok:=a.body.(*authPinBody);!ok {r.close();t.Fatal("not a native pinned body")}
  var dst []byte
  for {
    b,e:=r.next()
    if e==io.EOF {break}
    if e!=nil {r.close();t.Fatal(e)}
    dst=append(dst,b...)
  }
  r.close()
  if !bytes.Equal(dst,payload[off:off+4096]){t.Fatal("exact range",off)}
 }
 c:=l.s.xdprogs
 if c.gq!=nil || len(c.nq)!=1 || c.stats().Entries!=0 {t.Fatal("pin must track one scan key without touching admission history")}
}
