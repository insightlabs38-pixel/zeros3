package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "math/rand/v2"
 "os"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)

var ma1005Mode,ma1005SourceRead,ma1005SourceBytes atomic.Int64

func TestMA1005ShiftedSource(t *testing.T){
 g:=rand.New(rand.NewPCG(368,12))
 payload:=make([]byte,bitPatchFrameSize+9)
 for i:=range payload{payload[i]=byte(g.Uint32())}
 for shift:=range 8{
  for _,n:=range []int{1,7,8,9,17,31,32,33,4096,bitPatchFrameSize}{
   program:=[]byte{1}
   program=binary.AppendUvarint(program,uint64(n*2+1))
   program=binary.AppendUvarint(program,uint64(shift))
   read:=func(a,b int)([]byte,error){return payload[a:a+b],nil}
   ma1005Mode.Store(0);want,e:=bitPatchApplyFrame(program,n,len(payload),read);mustOK(t,e)
   ma1005Mode.Store(4);got,e:=bitPatchApplyFrame(program,n,len(payload),read);mustOK(t,e)
   if !bytes.Equal(want,got){t.Fatal("wide shifted copy changed valid bytes")}
  }
 }
 ma1005Mode.Store(0)
}

func ma1005Publish(t *testing.T,l *authLab, key string, base []byte, piece,shift int)[]byte{
 t.Helper()
 target:=make([]byte,len(base)-1)
 for i:=range target{target[i]=base[i]>>shift|base[i+1]<<(8-shift)}
 l.put(key,target)
 mustOK(t,l.s.ensureFeature(agFeature))
 p:=repObject{Kind:repKindBitPatch,Size:int64(len(target))}
 b:=l.s.newCASBatch();defer b.Abort()
 for i:=0;i<len(base);i+=piece{
  raw:=base[i:min(i+piece,len(base))]
  h,e:=b.Add(raw);mustOK(t,e)
  p.Members=append(p.Members,repMember{Role:repStored,SHA:h,Size:int64(len(raw))})
 }
 mustOK(t,b.Flush())
 p.Recipe=binary.AppendUvarint(nil,uint64(len(p.Members)))
 var patch gf2NativePatch
 for i:=0;i<len(target);i+=bitPatchFrameSize{
  f:=target[i:min(i+bitPatchFrameSize,len(target))]
  prog:=binary.AppendUvarint([]byte{1},uint64(len(f)*2+1))
  prog=binary.AppendUvarint(prog,uint64(i*8+shift))
  h:=sha256.Sum256(prog)
  p.Members=append(p.Members,repMember{Role:repStored,SHA:h,Size:int64(len(prog))})
  patch.programs=append(patch.programs,prog)
  fh:=sha256.Sum256(f)
  p.Recipe=append(p.Recipe,fh[:]...)
 }
 v,e:=p.marshal();mustOK(t,e);patch.record=v
 _,e=gf2CommitNativePatch(l.s,l.man(key),target,patch);mustOK(t,e)
 return target
}

func TestMA1005NativeBitPatch(t *testing.T){
 cases:=[]struct{name,file string;piece,shift int}{
  {"pe-shifted-wide-roster","../../ma990/data/gofmt-windows.exe",2048,5},
  {"elf-aligned-small-roster","../../ma992/data/link-linux",64<<10,0},
 }
 for _,f:=range cases{
  t.Run(f.name,func(t *testing.T){
   src,e:=os.ReadFile(f.file);mustOK(t,e)
   src=src[:min(len(src),2304<<10)]
   l:=newAuthLab(t)
   key:="artifact"
   want:=ma1005Publish(t,l,key,src,f.piece,f.shift)
   signed:=gf2SignedReader(t,l)
   arms:=[]int64{0,1,2,4,7,8}
   for _,a:=range arms{
    ma1005Mode.Store(a)
    if got:=signed(key,0,0);!bytes.Equal(want,got){t.Fatal("whole native bit patch differs")}
   }
   type expected struct{reads,phy int64}
   calls:=map[string]expected{}
   for round:=range 5{
    for j:=range arms{
     arm:=arms[(round+j)%len(arms)]
     ma1005Mode.Store(arm)
     for _,cfg:=range []struct{lane string;n,off int}{
      {"short",4096,7200},{"boundary",4096,bitPatchFrameSize-999},{"wide",512<<10,451},
     }{
      before,prev:=ma1005SourceRead.Load(),ma1005SourceBytes.Load()
      r0:=l.s.rep.rangeReads.Load()
      var a,b runtime.MemStats
      runtime.GC();runtime.ReadMemStats(&a)
      start:=time.Now()
      for i:=range 6 {
       x:=cfg.off+i*(4*bitPatchFrameSize+27)
       if got:=signed(key,x,cfg.n);!bytes.Equal(want[x:x+cfg.n],got){t.Fatal("native signed bit patch differs")}
      }
      elapsed:=time.Since(start)
      runtime.ReadMemStats(&b)
      if l.s.rep.rangeReads.Load()-r0!=6{t.Fatal("no native range route")}
      stats:=expected{ma1005SourceRead.Load()-before,ma1005SourceBytes.Load()-prev}
      if arm==0{calls[cfg.lane]=stats}else if stats!=calls[cfg.lane]{t.Fatal("source work changed")}
      t.Logf("MA1005 native=%s lane=%s round=%d arm=%d B=%d N=%d wall=%d loads=%d bytes=%d",f.name,cfg.lane,round,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,elapsed.Nanoseconds(),stats.reads,stats.phy)
     }
    }
   }
  })
 }
 ma1005Mode.Store(0)
}
