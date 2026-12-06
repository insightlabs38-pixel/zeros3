#!/usr/bin/env python3
"""Return encoded windows after tight runs only when their outputs cannot alias them."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (r *packRunReader) read(')
j=s.index('// nativeColdRecords',i)
f=s[i:j]
a='''var inflate int
	for _, l := range locs {
		if l.codec != packCodecRaw {
			inflate += int(l.logical)
		}
	}'''
assert f.count(a)==1
f=f.replace(a,'''var inflate int
 releaseStored:=r.tight
 for _,l:=range locs{
  if l.codec!=packCodecRaw{inflate+=int(l.logical)}
  // Raw records expose views into buf. Only the listed decoders own
  // independent output; a future codec must opt in to releasing scratch.
  if !isBlockedCodec(l.codec)&&l.codec!=packCodecDeflate&&l.codec!=packCodecPreset&&l.codec!=packCodecNativeDict{
   releaseStored=false
  }
 }''',1)
a='return out, errs\n}'
assert f.count(a)==1
f=f.replace(a,'''if releaseStored{
  pipeReadBuffers.put(r.buf)
  r.buf=nil
 }
 return out,errs
}''',1)
s=s[:i]+f+s[j:]
a='''confirmed under a maintenance pin. Only the serial path consults it: a
	// pipelined ingest hashes every chunk off the request goroutine, which at
	// one client finished DF20's 57 MiB completions sooner than skipping work.'''
assert s.count(a)==1
s=s.replace(a,'''confirmed under a maintenance pin. Both serial and pipelined ingest
	// resolve the cursor in producer order before deciding which chunk hashes
	// need recomputing. Only local verified bytes supply this callback.''',1)
sys.stdout.write(s)
