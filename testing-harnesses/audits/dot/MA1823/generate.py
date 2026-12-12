from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='type packHandles struct {\n\tst *packState'
assert s.count(o)==1
s=s.replace(o,o+'''
 // Enabled only by a worker that discards the returned raw slice before
 // asking for another record. Ordinary reads retain their own allocation.
 ma1823Verify bool
 ma1823Scratch []byte
''')
a=s.index('func (st *packState) readPackedRecord(')
b=s.index('// decodePackPayload turns',a)
x=s[a:b]
o='buf := make([]byte, rh+int64(loc.stored))'
assert x.count(o)==1
x=x.replace(o,'''size:=int(rh)+int(loc.stored)
 var buf []byte
 if h!=nil&&h.ma1823Verify&&loc.codec==packCodecRaw{
  if cap(h.ma1823Scratch)<size{
   h.ma1823Scratch=make([]byte,size)
   ma1823Growth.Add(1)
  }
  buf=h.ma1823Scratch[:size]
 }else{buf=make([]byte,size)}''')
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) carryLivePacksOnce');b=s.index('func repackStore(',a)
x=s[a:b]
o='parallelForState(len(need), maintWorkers(), 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,'
assert x.count(o)==1
x=x.replace(o,'parallelForState(len(need), maintWorkers(), 32, func() *packHandles { return &packHandles{ma1823Verify:ma1823Mode&&enc.privateStageFDs&&dest==nil} }, (*packHandles).close,')
s=s[:a]+x+s[b:]
s+='\nvar ma1823Mode bool\nvar ma1823Growth atomic.Int64\n'
p.write_text(s)
