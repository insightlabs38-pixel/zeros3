#!/usr/bin/env python3
"""Move a small raw tail into an already allocated decode arena, never into a new buffer."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (r *packRunReader) read(')
j=s.index('// nativeColdRecords',i)
f=s[i:j]
a='return out, errs\n}'
assert f.count(a)==1
f=f.replace(a,'''if r.tight&&inflate!=0&&cap(r.arena)>inflate{
  // Raw output slices alias buf; the other supported decoders own
  // independent output. Move small verified raw slices only when they
  // already fit in unused arena capacity, without leasing more memory.
  rawBytes:=0
  valid:=true
  for k,l:=range locs{
   switch{
   case l.codec==packCodecRaw:
    rawBytes+=len(out[k])
   case isBlockedCodec(l.codec)||l.codec==packCodecDeflate||l.codec==packCodecPreset||l.codec==packCodecNativeDict:
   default:
    valid=false
   }
  }
  if valid&&rawBytes>0&&rawBytes<=256<<10&&rawBytes<=cap(r.arena)-inflate{
   tail:=r.arena[inflate:inflate+rawBytes]
   for k,l:=range locs{
    if l.codec!=packCodecRaw||len(out[k])==0{continue}
    n:=copy(tail,out[k])
    out[k]=tail[:n:n]
    tail=tail[n:]
   }
   pipeReadBuffers.put(r.buf)
   r.buf=nil
  }
 }
 return out,errs
}''',1)
s=s[:i]+f+s[j:]
a='''confirmed under a maintenance pin. Only the serial path consults it: a
	// pipelined ingest hashes every chunk off the request goroutine, which at
	// one client finished DF20's 57 MiB completions sooner than skipping work.'''
assert s.count(a)==1
s=s.replace(a,'''confirmed under a maintenance pin. Serial and pipelined ingest both
	// resolve the cursor in producer order. Only verified local bytes may
	// supply this callback.''',1)
sys.stdout.write(s)
