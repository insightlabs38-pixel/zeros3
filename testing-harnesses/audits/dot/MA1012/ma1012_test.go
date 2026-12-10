package main
import ("bytes";"crypto/sha256";"encoding/binary";"os";"runtime";"sync/atomic";"testing";"time")
var ma1012Mode,ma1012Layouts,ma1012Loads atomic.Int64
func ma1012Publish(t *testing.T, l *authLab, key string, base []byte, piece, shift int) []byte {
	t.Helper()
	target := make([]byte, len(base)-1)
	for i := range target {
		target[i] = base[i]>>shift | base[i+1]<<(8-shift)
	}
	l.put(key, target)
	mustOK(t, l.s.ensureFeature(agFeature))
	p := repObject{Kind: repKindBitPatch, Size: int64(len(target))}
	b := l.s.newCASBatch()
	defer b.Abort()
	for i := 0; i < len(base); i += piece {
		raw := base[i:min(i+piece, len(base))]
		h, e := b.Add(raw)
		mustOK(t, e)
		p.Members = append(p.Members, repMember{Role: repStored, SHA: h, Size: int64(len(raw))})
	}
	mustOK(t, b.Flush())
	p.Recipe = binary.AppendUvarint(nil, uint64(len(p.Members)))
	var patch gf2NativePatch
	for i := 0; i < len(target); i += bitPatchFrameSize {
		f := target[i:min(i+bitPatchFrameSize, len(target))]
		prog := binary.AppendUvarint([]byte{1}, uint64(len(f)*2+1))
		prog = binary.AppendUvarint(prog, uint64(i*8+shift))
		if i/bitPatchFrameSize%2==0{prog=append([]byte{0},f...)}
 h := sha256.Sum256(prog)
		p.Members = append(p.Members, repMember{Role: repStored, SHA: h, Size: int64(len(prog))})
		patch.programs = append(patch.programs, prog)
		fh := sha256.Sum256(f)
		p.Recipe = append(p.Recipe, fh[:]...)
	}
	v, e := p.marshal()
	mustOK(t, e)
	patch.record = v
	_, e = gf2CommitNativePatch(l.s, l.man(key), target, patch)
	mustOK(t, e)
	return target
}


func TestMA1012MixedFrames(t *testing.T){
 for _,x:=range []struct{name,file string;piece,shift int}{
  {"pe","../../ma992/data/asm-windows.exe",2048,3},{"elf","../../ma990/data/go-linux",65536,0},
 }{
  t.Run(x.name,func(t *testing.T){
   src,e:=os.ReadFile(x.file);mustOK(t,e)
   src=src[:min(len(src),2<<20)]
   l:=newAuthLab(t)
   want:=ma1012Publish(t,l,"mixed",src,x.piece,x.shift)
   read:=gf2SignedReader(t,l)
   arms:=[]int64{0,1,2,3,8}
   for _,arm:=range arms{ma1012Mode.Store(arm);if got:=read("mixed",0,0);!bytes.Equal(got,want){t.Fatal("native whole output differs")}}
   for round:=range 4{for j:=range arms{
    arm:=arms[(j+round)%len(arms)]
    ma1012Mode.Store(arm)
    for _,fresh:=range []bool{false,true}{
     for _,q:=range []struct{lane string;off,n int}{
      {"stored",1024,4096},{"copy",bitPatchFrameSize+1024,4096},{"wide",37,128<<10},
     }{
      l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
      if !fresh{if got:=read("mixed",q.off,q.n);!bytes.Equal(got,want[q.off:q.off+q.n]){t.Fatal("warm proof failed")}}
      prior,bc:=ma1012Layouts.Load(),ma1012Loads.Load()
      rc:=l.s.rep.rangeReads.Load()
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      w:=time.Now()
      for i:=range 12{
       off:=q.off+(i%5)*bitPatchFrameSize*2
       if fresh{l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))}
       if got:=read("mixed",off,q.n);!bytes.Equal(got,want[off:off+q.n]){t.Fatal("native mixed output differs")}
      }
      dur:=time.Since(w)
      runtime.ReadMemStats(&b)
      if l.s.rep.rangeReads.Load()-rc!=12{t.Fatal("range route not exercised")}
      t.Logf("MA1012 fixture=%s lane=%s fresh=%v round=%d arm=%d B=%d N=%d wall=%d parses=%d sourced=%d",x.name,q.lane,fresh,round,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,dur.Nanoseconds(),ma1012Layouts.Load()-prior,ma1012Loads.Load()-bc)
     }
    }
   }}
  })
 }
 ma1012Mode.Store(0)
}
