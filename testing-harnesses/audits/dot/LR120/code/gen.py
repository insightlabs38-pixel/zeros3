#!/usr/bin/env python3
"""Test-only exact ingest pipeline with demand-controlled buffer acquisition."""
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
i=s.index('type pipeBatch struct')
a=s.index('func (s *Store) ingestPipelined(',i)
b=s.index('func (s *Store) ingestPipelinedTo(',a)
j=s.index('// =============================================================================',b)
f=s[i:a]+s[b:j]
for x,y in (('pipeBatch','lr120Batch'),('ingestPipe','lr120Pipe'),('newIngestPipe','lr120NewPipe'),('ingestPipelinedTo','lr120Ingest')):
 f=re.sub(r'\b'+x+r'\b',y,f)
f=f.replace('owned    [pipeBuffers]*[]byte','owned    [pipeBuffers]*[]byte\n leased int')
assert 'leased int' in f
a='func lr120NewPipe(objSum, etagSum hash.Hash) *lr120Pipe'
assert f.count(a)==1
f=f.replace(a,'func lr120NewPipe(objSum,etagSum hash.Hash,initial int)*lr120Pipe')
a=f.index('for i := range pipeBuffers {')
z=f.index('p.hashers.Add(1)',a)
f=f[:a]+'''for range initial{p.free<-p.lease()}
 '''+f[z:]
i=f.index('func (p *lr120Pipe) release(')
f=f[:i]+'''func(p *lr120Pipe)lease()*lr120Batch{
 pb:=pipeBufPool.Get().(*[]byte)
 p.owned[p.leased]=pb
 p.leased++
 return &lr120Batch{pb:pb,buf:*pb,ready:make(chan struct{},1)}
}
func(p *lr120Pipe)take()*lr120Batch{
 select{case b:=<-p.free:return b;default:}
 if p.leased<len(p.owned){return p.lease()}
 return <-p.free
}
'''+f[i:]
a='opt ingestOptions, sink chunkSink)'
f=f.replace(a,'opt ingestOptions,sink chunkSink,initial int,leases *int)')
f=f.replace('p := lr120NewPipe(objSum, etagSum)','p:=lr120NewPipe(objSum,etagSum,initial)\n defer func(){*leases=p.leased}()')
a='b := <-p.free'
# Only replace the producer site, not the nonblocking take helper.
a=f.index(a,f.index('func (s *Store) lr120Ingest('))
f=f[:a]+f[a:].replace('b := <-p.free','b:=p.take()',1)

f=f.replace('leased int','leased int\n meter *lr120Meter',1)
f=f.replace('initial int)*lr120Pipe','initial int,meter *lr120Meter)*lr120Pipe')
f=f.replace('consume: 2,','consume: 2, meter:meter,',1)
f=f.replace('p.leased++','p.leased++\n if p.meter!=nil{p.meter.add(1)}')
f=f.replace('for i,pb:=range p.owned','for i,pb:=range p.owned')  # original text is gofmt-formatted
f=f.replace('for len(p.free) > 0', 'if p.meter!=nil{p.meter.add(-int32(p.leased))}\n for len(p.free) > 0',1)
f=f.replace('leases *int)','leases *int,meters ...*lr120Meter)')
f=f.replace('p:=lr120NewPipe(objSum,etagSum,initial)','var meter *lr120Meter\n if len(meters)>0{meter=meters[0]}\n p:=lr120NewPipe(objSum,etagSum,initial,meter)')
f+='''
type lr120Meter struct{ live,peak atomic.Int32 }
func(m *lr120Meter)add(n int32){
 l:=m.live.Add(n)
 for p:=m.peak.Load();l>p;p=m.peak.Load(){if m.peak.CompareAndSwap(p,l){break}}
}
'''

f=f.replace('meter *lr120Meter','limit int\n meter *lr120Meter',1)  # struct only
f=f.replace('if p.leased<len(p.owned)','if p.leased<p.limit')
f=f.replace('consume: 2, meter:meter,','consume: 2, meter:meter, limit:pipeBuffers,',1)
f=f.replace('for range initial{p.free<-p.lease()}','if initial<0{p.limit=-initial;initial=0}\n for range initial{p.free<-p.lease()}')
print('package main\nimport("crypto/md5";"crypto/sha256";"encoding/hex";"fmt";"hash";"io";"slices";"sync";"sync/atomic")\n'+f)
