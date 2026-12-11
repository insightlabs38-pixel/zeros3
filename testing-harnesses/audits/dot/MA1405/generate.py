from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='func verifyPackFileSeed('
i=s.index(a)
s=s[:i]+'var ma1405SizedProof atomic.Bool\n\n'+s[i:]
i=s.index(a)
a='payload := make([]byte, maxPackedChunkBytes)'
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''storedCap,logicalCap:=maxPackedChunkBytes,maxPackedChunkBytes
 if ma1405SizedProof.Load(){
   // statPackFile already checked every indexed codec and size.
   storedCap,logicalCap=0,0
   for _,e:=range entries{
      storedCap=max(storedCap,int(e.stored))
      if e.codec!=packCodecRaw{logicalCap=max(logicalCap,int(e.logical))}
   }
 }
 payload:=make([]byte,storedCap)''',1)
a='decoded = make([]byte, maxPackedChunkBytes)'
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'decoded=make([]byte,logicalCap)',1)
(p/'src/zeros3.go').write_text(s)
