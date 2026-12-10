package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)

var ma1003Mode atomic.Int64
func TestMA1003GhostTrace(t *testing.T){
 cases:=[]struct{name string;n int}{{"fits",2048},{"rollover",550000}}
 for _,q:=range cases{
  keys:=make([]winKey,q.n)
  for i:=range keys{
   idx:=i
   if i>150&&i%7==0{idx=i-113}
   if i>80050&&i%17==0{idx=i-80041}
   keys[i].idx=int64(idx)
   binary.LittleEndian.PutUint64(keys[i].rep[:8],5)
  }
  want:=make([]bool,len(keys));cache:=newWinCache(8<<20)
  ma1003Mode.Store(0)
  for i,k:=range keys{want[i]=cache.want(k)}
  for round:=range 6{for j:=range 3{
   arm:=[]int64{0,1,8}[(j+round)%3]
   ma1003Mode.Store(arm)
   cache:=newWinCache(8<<20)
   runtime.GC();var before,after runtime.MemStats
   runtime.ReadMemStats(&before)
   start:=time.Now()
   for i,k:=range keys{if cache.want(k)!=want[i]{t.Fatalf("ghost FIFO differs at %d",i)}}
   elapsed:=time.Since(start)
   runtime.ReadMemStats(&after)
   for i:=range cache.sh{
    if len(cache.sh[i].ghost)!=len(cache.sh[i].ghostQ)||len(cache.sh[i].ghost)>winGhost{t.Fatal("unbounded ghost set")}
   }
   t.Logf("MA1003 ghost=%s round=%d arm=%d B=%d wall=%d bypass=%d",q.name,round,arm,after.TotalAlloc-before.TotalAlloc,elapsed.Nanoseconds(),cache.st.bypass.Load())
  }}
 }
 ma1003Mode.Store(0)
}

func TestMA1003Windows(t *testing.T){
 for _,name:=range []string{"link-linux","asm-windows.exe"}{
  raw,e:=os.ReadFile("../../ma992/data/"+name);mustOK(t,e)
  im,e:=exeParse(raw);mustOK(t,e)
  var code exeRegion
  for _,r:=range im.regions{if r.code&&r.size>code.size{code=r}}
  if code.size<64*winSize{t.Fatal("large enough validated executable text required")}
  l:=newAuthLab(t);l.put("exe",raw)
  root,can,e:=l.s.repConstructCanon(l.man("exe"),nil,0,nil,true);mustOK(t,e)
  defer can.close()
  canonical,e:=io.ReadAll(io.NewSectionReader(can.File,0,can.Size));mustOK(t,e)
  b,e:=g1Pin(l.s,canonical);mustOK(t,e)
  if b!=can.SHA{t.Fatal("canonical binding differs")}
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(raw),Size:int64(len(raw)),Gen:1,Form:authFormRep,Root:root,Depth:1,Bases:[]xdBaseRef{{SHA:b,Size:can.Size}},Sketch:make([]uint64,16)}))
  src:=l.s.newRepSource(root.Descs,nil);defer src.close()
  env:=&repEnv{Src:src,Limits:repProdLimits,Body:func(h [32]byte,n int64)(io.ReaderAt,error){
    if h!=can.SHA||n!=can.Size{return nil,errRepMissing};return can.File,nil
  }}
  var full bytes.Buffer
  n,h,e:=env.reconstruct(root.Rep,&full);mustOK(t,e)
  if h!=sha256.Sum256(raw)||n!=int64(len(raw))||!bytes.Equal(full.Bytes(),raw){t.Fatal("whole reconstruction differs")}
  cr:=Credentials{AccessKeyID:"MA1003_LOCAL",SecretAccessKey:"local-fixture-only"}
  signer:=testSigner{accessKey:cr.AccessKeyID,secretKey:cr.SecretAccessKey,region:"us-east-1"}
  srv:=httptest.NewServer(NewServer(l.s,cr,"us-east-1"));defer srv.Close()
  read:=func(off,n int64){
   resp:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b/exe",nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+n-1)})
   b,e:=io.ReadAll(resp.Body);resp.Body.Close();mustOK(t,e)
   if resp.StatusCode!=206||resp.Header.Get("Content-Range")!=fmt.Sprintf("bytes %d-%d/%d",off,off+n-1,len(raw))||!bytes.Equal(b,raw[off:off+n]){
    t.Fatal("signed cached range differs")
   }
  }
  l.s.SetWindowCache(0)
  read(code.off+1024,4096) // prewarm representation metadata outside the window-cache matrix
  type statsTuple [8]int64
  expected:=map[[2]int]statsTuple{}
  seq:=[]int64{0,1,2,3,4,7,8}
  for round:=range 4{for j:=range seq{
   arm:=seq[(j+round)%len(seq)]
   ma1003Mode.Store(arm)
   for _,budget:=range []int{256<<10,8<<20}{
    l.s.SetWindowCache(int64(budget))
    for lane:=range 2 {
     l.s.SetWindowCache(int64(budget));runtime.GC()
     var m0,m1 runtime.MemStats
     runtime.ReadMemStats(&m0)
     route:=l.s.rep.rangeReads.Load(); start:=time.Now()
     for cycle:=range 3{for i:=range 24{
      block:=int64(i%4)
      if lane==1{block=int64((i*13+cycle)%41)}
      off:=code.off+block*winSize+1024
      n:=int64(4096);if lane==1&&i%6==0{n=winSize+1024}
      read(off,n)
     }}
     elapsed:=time.Since(start)
     runtime.ReadMemStats(&m1)
     if l.s.rep.rangeReads.Load()-route!=72{t.Fatal("did not use native executable path")}
     st:=l.s.WindowCacheStats()
     tuple:=statsTuple{st.Hits,st.Misses,st.Joins,st.Evictions,st.Bypass,st.Corrupt,st.Bytes,st.DecodedBytes}
     key:=[2]int{budget,lane}
     if arm==0{expected[key]=tuple}else if arm&4==0&&tuple!=expected[key]{t.Fatalf("cache semantics differ %v vs %v",tuple,expected[key])}
     t.Logf("MA1003 signed=%s budget=%d lane=%d round=%d arm=%d B=%d wall=%d hits=%d misses=%d joins=%d bypass=%d dec=%d resident=%d",name,budget,lane,round,arm,m1.TotalAlloc-m0.TotalAlloc,elapsed.Nanoseconds(),st.Hits,st.Misses,st.Joins,st.Bypass,st.DecodedBytes,st.Bytes)
    }
   }
  }}
 }
 ma1003Mode.Store(0)
}
