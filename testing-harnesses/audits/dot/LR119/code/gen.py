#!/usr/bin/env python3
"""Extract the native ingest pipeline with independently changeable worker topology."""
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
i=s.index('type pipeBatch struct')
a=s.index('func (s *Store) ingestPipelined(',i)
b=s.index('func (s *Store) ingestPipelinedTo(',a)
j=s.index('// =============================================================================',b)
f=s[i:a]+s[b:j]
for orig,new in (('pipeBatch','lr119Batch'),('newIngestPipe','lr119NewPipe'),('ingestPipe','lr119Pipe'),('ingestPipelinedTo','lr119Ingest')):
 f=re.sub(r'\b'+orig+r'\b',new,f)
a='func lr119NewPipe(objSum, etagSum hash.Hash) *lr119Pipe'
assert f.count(a)==1
f=f.replace(a,'func lr119NewPipe(objSum, etagSum hash.Hash, fused bool, workers, buffers int) *lr119Pipe')
f=f.replace('pipeBuffers','buffers').replace('pipeSumWorkers','workers')
f=f.replace('go p.hashWorker(objSum, p.objCh)','var extra hash.Hash\n if fused {extra=etagSum}\n go p.hashWorker(objSum,extra,p.objCh)')
f=f.replace('if etagSum != nil {\n\t\tp.md5Ch', 'if etagSum != nil && !fused {\n\t\tp.md5Ch',1)
f=f.replace('go p.hashWorker(etagSum, p.md5Ch)','go p.hashWorker(etagSum,nil,p.md5Ch)')
f=f.replace('func (p *lr119Pipe) hashWorker(h hash.Hash, ch','func (p *lr119Pipe) hashWorker(h,extra hash.Hash, ch')
f=f.replace('h.Write(b.buf[:b.end])','h.Write(b.buf[:b.end])\n if extra!=nil{extra.Write(b.buf[:b.end])}')
f=f.replace('opt ingestOptions, sink chunkSink)', 'opt ingestOptions, sink chunkSink, fused bool, workers,buffers int)')
f=f.replace('p := lr119NewPipe(objSum, etagSum)','p := lr119NewPipe(objSum, etagSum,fused,workers,buffers)')

# Supply already-verified span identity only when the producer sees exactly the
# same recut start and length. The stateful span cursor remains on that goroutine.
f=f.replace('sums  [][32]byte','sums  [][32]byte\n verified []bool')
assert 'verified []bool' in f
f=f.replace('b.sums[i] = sha256.Sum256(b.buf[start:c])','if i>=len(b.verified)||!b.verified[i]{b.sums[i]=sha256.Sum256(b.buf[start:c])}')
a='if err := sink.Put(sum, chunk); err != nil {\n\t\t\t\treturn fmt.Errorf("cas write failed: %w", err)\n\t\t\t}'
assert f.count(a)==1
f=f.replace(a,'if i>=len(b.verified)||!b.verified[i]||!s.knownPresent(sum,len(chunk)){'+a+'}')
f=f.replace('var tail []byte // uncut','var dispatched int64\n var tail []byte // uncut')
a='b.sums = slices.Grow(b.sums[:0], len(b.cuts))[:len(b.cuts)]'
assert f.count(a)==1
f=f.replace(a,a+"""
 b.verified=b.verified[:0]
 if opt.known!=nil {
  b.verified=slices.Grow(b.verified,len(b.cuts))[:len(b.cuts)]
  start:=0
  for i,c:=range b.cuts{
   b.sums[i],b.verified[i]=opt.known(dispatched+int64(start),int64(c-start))
   start=c
  }
 }
 dispatched+=int64(b.end)
""")
print('package main\nimport("crypto/md5";"crypto/sha256";"encoding/hex";"fmt";"hash";"io";"slices";"sync";"sync/atomic")\n'+f)
