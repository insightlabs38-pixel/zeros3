#!/usr/bin/env python3
"""Lease ingest buffers only on demand, without changing the concurrency bound."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type ingestPipe struct')
j=s.index('// =============================================================================',s.index('func (s *Store) ingestPipelinedTo(',i))
f=s[i:j]
a='owned    [pipeBuffers]*[]byte'
assert f.count(a)==1
f=f.replace(a,a+'\n leased int',1)
a=f.index('for i := range pipeBuffers {')
z=f.index('p.hashers.Add(1)',a)
f=f[:a]+f[z:]
i2=f.index('func (p *ingestPipe) release(')
f=f[:i2]+'''// Only the producer requests buffers. Reuse a returned buffer first; only
// grow to the existing cap if all previously leased buffers are still busy.
func(p *ingestPipe)take()*pipeBatch{
 select{case b:=<-p.free:return b;default:}
 if p.leased==len(p.owned){return <-p.free}
 pb:=pipeBufPool.Get().(*[]byte)
 p.owned[p.leased]=pb
 p.leased++
 return &pipeBatch{pb:pb,buf:*pb,ready:make(chan struct{},1)}
}

'''+f[i2:]
a='b := <-p.free'
i2=f.index(a,f.index('func (s *Store) ingestPipelinedTo('))
f=f[:i2]+f[i2:].replace(a,'b := p.take()',1)
sys.stdout.write(s[:i]+f+s[j:])
