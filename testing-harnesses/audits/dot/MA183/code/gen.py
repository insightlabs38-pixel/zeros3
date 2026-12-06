#!/usr/bin/env python3
"""Carry authenticated local multipart spans through the native recut pipeline."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type pipeBatch struct')
j=s.index('// =============================================================================',s.index('func (s *Store) ingestPipelinedTo(',i))
f=s[i:j]
a='sums  [][32]byte'
assert f.count(a)==1
f=f.replace(a,a+'\n verified []bool',1)
a='''start := 0
			for i, c := range b.cuts {
				b.sums[i] = sha256.Sum256(b.buf[start:c])
				start = c
			}'''
assert f.count(a)==1
f=f.replace(a,'''start:=0
   if len(b.verified)==0{
    for i,c:=range b.cuts{b.sums[i]=sha256.Sum256(b.buf[start:c]);start=c}
   }else{
    for i,c:=range b.cuts{
     if !b.verified[i]{b.sums[i]=sha256.Sum256(b.buf[start:c])}
     start=c
    }
   }''',1)
a='''if err := sink.Put(sum, chunk); err != nil {
				return fmt.Errorf("cas write failed: %w", err)
			}'''
assert f.count(a)==1
f=f.replace(a,'if len(b.verified)==0||!b.verified[i]||!s.knownPresent(sum,len(chunk)){'+a+'}',1)
a='var tail []byte // uncut'
assert f.count(a)==1
f=f.replace(a,'var dispatched int64\n '+a,1)
a='b.sums = slices.Grow(b.sums[:0], len(b.cuts))[:len(b.cuts)]'
assert f.count(a)==1
f=f.replace(a,a+'''
  b.verified=b.verified[:0]
  if opt.known!=nil{
   // The internal part reader already verified these bytes. Resolve the
   // stateful cursor in producer order, before concurrent hash dispatch.
   b.verified=slices.Grow(b.verified,len(b.cuts))[:len(b.cuts)]
   start:=0
   for i,c:=range b.cuts{
    b.sums[i],b.verified[i]=opt.known(dispatched+int64(start),int64(c-start))
    start=c
   }
  }
  dispatched+=int64(b.end)
 ''',1)
sys.stdout.write(s[:i]+f+s[j:])
