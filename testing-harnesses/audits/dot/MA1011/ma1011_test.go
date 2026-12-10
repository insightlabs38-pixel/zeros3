package main

import ("bytes";"crypto/sha256";"encoding/binary";"os";"testing")

func ma1011Publish(t *testing.T, l *authLab, key string, base []byte, piece, shift int) []byte {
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


func TestMA1011NativeJoinedCopy(t *testing.T){
 cases:=[]struct{name,file string;piece,shift int}{
  {"pe","../../ma992/data/asm-windows.exe",4096,3},
  {"elf","../../ma990/data/go-linux",65536,0},
 }
 for _,f:=range cases{
  t.Run(f.name,func(t *testing.T){
   src,e:=os.ReadFile(f.file);mustOK(t,e)
   src=src[:min(len(src),980<<10)]
   l:=newAuthLab(t)
   want:=ma1011Publish(t,l,"artifact",src,f.piece,f.shift)
   signed:=gf2SignedReader(t,l)
   if got:=signed("artifact",0,0);!bytes.Equal(want,got){t.Fatal("whole native bit patch differs")}
   reads:=l.s.rep.rangeReads.Load()
   count:=int64(0)
   for i:=range 24{
    for _,op:=range []struct{off,n int}{{startOffset(i),4096},{startOffset(i)+12200,8192},{4*i,98304}}{
     if got:=signed("artifact",op.off,op.n);!bytes.Equal(got,want[op.off:op.off+op.n]){t.Fatal("signed joined output differs")}
     count++
    }
   }
   if l.s.rep.rangeReads.Load()!=reads+count{t.Fatal("native range path not used")}
  })
 }
}
func startOffset(i int)int{return (i%12)*(bitPatchFrameSize+1957)+1437}
