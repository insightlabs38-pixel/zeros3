#!/usr/bin/env python3
"""Compare when copying raw aliases lets a mixed run release its larger stored window."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('type packRunReader struct {','type packRunReader struct {\n lr122Copied int\n lr122Arena bool',1)
i=s.index('func (r *packRunReader) read(')
j=s.index('// nativeColdRecords',i)
f=s[i:j]
a='''if releaseStored {
		pipeReadBuffers.put(r.buf)
		r.buf = nil
	}'''
assert f.count(a)==1
f=f.replace(a,a+'''
 if r.tight && lr122Mode!=0 && r.buf!=nil {
  rawBytes:=0
  for i,l:=range locs{if l.codec==packCodecRaw{rawBytes+=len(out[i])}}
  if rawBytes>0{
   slack:=cap(r.arena)-inflate
   small,_:=pipeRunClass(rawBytes)
   var own []byte
   fromArena:=rawBytes<=slack
   if fromArena{own=r.arena[inflate:inflate+rawBytes]
   }else if lr122Mode==2&&small<=cap(r.buf)/4{own=pipeReadBuffers.get(rawBytes)}
   if own!=nil{
 r.lr122Copied=rawBytes;r.lr122Arena=fromArena
    off:=0
    for i,l:=range locs{
     if l.codec!=packCodecRaw||len(out[i])==0{continue}
     n:=copy(own[off:],out[i])
     out[i]=own[off:off+n:off+n]
     off+=n
    }
    pipeReadBuffers.put(r.buf)
    r.buf=nil
    if !fromArena{r.buf=own}
   }
  }
 }
''',1)
sys.stdout.write(s[:i]+'var lr122Mode int\n\n'+f+s[j:])
