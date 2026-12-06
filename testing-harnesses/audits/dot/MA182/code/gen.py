#!/usr/bin/env python3
"""Return all request-owned ingest buffers after worker shutdown, even on early failure."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type ingestPipe struct')
j=s.index('func (s *Store) ingestPipelined(',i)
f=s[i:j]
a='free     chan *pipeBatch'
assert f.count(a)==1
f=f.replace(a,a+'\n owned [pipeBuffers]*[]byte',1)
a='for range pipeBuffers {\n\t\tpb := pipeBufPool.Get().(*[]byte)'
assert f.count(a)==1
f=f.replace(a,'for i:=range pipeBuffers{\n pb:=pipeBufPool.Get().(*[]byte)\n p.owned[i]=pb',1)
a='''for len(p.free) > 0 {
		pipeBufPool.Put((<-p.free).pb)
	}'''
assert f.count(a)==1
f=f.replace(a,'''// All workers have joined. On a failed read the producer may still own
 // its buffer; on a failed write the writer may still own queued buffers.
 // The availability queue is therefore not a complete ownership ledger.
 for i,pb:=range p.owned{
  if pb!=nil{pipeBufPool.Put(pb);p.owned[i]=nil}
 }
 for len(p.free)>0{<-p.free}''',1)
sys.stdout.write(s[:i]+f+s[j:])
