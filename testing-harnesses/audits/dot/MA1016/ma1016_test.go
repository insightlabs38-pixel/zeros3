package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "runtime"
 "testing"
 "time"
)
func TestMA1016DenserBitPatch(t *testing.T){
 for _,row:=range []struct{kind,src,dst string}{
  {"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"nginx","release-1.26.3.tar.gz","release-1.29.4.tar.gz"},
  {"curl","curl-8_10_1.tar.gz","curl-8_17_0.tar.gz"},
 }{
  t.Run(row.kind,func(t *testing.T){
   dir:="../../ma849/archives/"
   base,e:=os.ReadFile(dir+row.src);mustOK(t,e)
   target,e:=os.ReadFile(dir+row.dst);mustOK(t,e)
   var members []repMember
   for i:=0;i<len(base);i+=32<<10{
    b:=base[i:min(i+(32<<10),len(base))]
    members=append(members,repMember{Role:repStored,SHA:sha256.Sum256(b),Size:int64(len(b))})
   }
   arms:=[]struct{mode int64;stride int}{{0,4},{2,4},{2,2},{2,1},{16,4}}
   var incumbent gf2NativePatch
   var recordIds [5][32]byte
   for round:=range 4{for j:=range arms{
    arm:=(j+round)%len(arms)
    cfg:=gf2MatchConfig{alignments:8,stride:arms[arm].stride,minimum:8,extendBack:true,relative:true}
    ma1009Mode.Store(arms[arm].mode)
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    c,w:=ma1009CPU(),time.Now()
    n,p,e:=gf2PrepareNativePatch(members,base,target,cfg)
    dur,cpu:=time.Since(w),ma1009CPU()-c
    runtime.ReadMemStats(&b);mustOK(t,e)
    h:=sha256.Sum256(p.record)
    if round==0{
     recordIds[arm]=h
     if arm==0{incumbent=p}
    }else if h!=recordIds[arm]{t.Fatal("planner was not deterministic")}
    if cfg.stride==4&&!bytes.Equal(p.record,incumbent.record){t.Fatal("filter alone changed the program")}
    size:=len(p.record)
    for ix,f:=range p.programs{
     if cfg.stride==4&&!bytes.Equal(f,incumbent.programs[ix]){t.Fatal("four-stride frame code changed")}
     off:=ix*bitPatchFrameSize
     restored,e:=bitPatchApplyFrame(f,min(bitPatchFrameSize,len(target)-off),len(base),func(a,c int)([]byte,error){return base[a:a+c],nil});mustOK(t,e)
     if !bytes.Equal(restored,target[off:off+len(restored)]){t.Fatal("denser target did not restore")}
     size+=len(f)
    }
    t.Logf("MA1016 corpus=%s round=%d arm=%d stride=%d cpu=%d wall=%d B=%d index=%d own=%d wire=%d copied=%d record=%x",row.kind,round,arm,cfg.stride,cpu,dur.Microseconds(),b.TotalAlloc-a.TotalAlloc,ma1009Keys.Load(),p.ownBytes(),size,n,h)
   }}
  })
 }
 ma1009Mode.Store(0)
}
