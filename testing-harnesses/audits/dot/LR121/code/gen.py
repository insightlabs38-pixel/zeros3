#!/usr/bin/env python3
"""Test-only early release of a pipelined pack's encoded buffer when no raw views can alias it."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (r *packRunReader) read(')
j=s.index('// nativeColdRecords',i)
f=s[i:j]
a='return out, errs\n}'
assert f.count(a)==1
f=f.replace(a,'''if lr121DropStored && r.tight {
 raw:=false
 for _,loc:=range locs{
  if loc.codec==packCodecRaw{raw=true;break}
 }
 if !raw{
  pipeReadBuffers.put(r.buf)
  r.buf=nil
 }
 }
 return out,errs
}''',1)
sys.stdout.write(s[:i]+'var lr121DropStored bool\n\n'+f+s[j:])
