#!/usr/bin/env python3
"""Avoid repeated physical reads of adjacent equal, authenticated manifest chunks."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type pipeTask struct')
j=s.index('// finish stops the reader',i)
f=s[i:j]
f=f.replace('first, n int','repeat bool\n first, n int',1)
a='''t := &pipeTask{first: i, n: 1, done: make(chan struct{})}
		if sums, locs, ok := pl.planOnly(i, p.m.sum(i), start); ok {'''
assert f.count(a)==1
f=f.replace(a,'''t:=&pipeTask{first:i,n:1,done:make(chan struct{})}
  sum:=p.m.sum(i)
  if width:=p.m.length(i);width>0{
   // A run of exact adjacent references needs one verified CAS read.
   // Keep each logical position and charge within the existing budget.
   limit:=max(1,min(int64(64),(pipeInflightBytes-p.inflight)/width))
   for int64(t.n)<limit&&i+t.n<p.m.chunkCount()&&p.m.start(i+t.n)<=p.rng.end{
    k:=i+t.n
    if p.m.length(k)!=width||p.m.sum(k)!=sum{break}
    t.n++
   }
  }
  if t.n>1{
   t.repeat=true
   t.sums=[][32]byte{sum}
  }else if sums, locs, ok := pl.planOnly(i,sum,start); ok {''',1)
a='t.sums = [][32]byte{p.m.sum(i)}'
assert f.count(a)==1
f=f.replace(a,'t.sums = [][32]byte{sum}',1)
a='sum := p.cur.sums[k]'
assert f.count(a)==1
f=f.replace(a,'''wireK:=k
  if p.cur.repeat{wireK=0}
  sum:=p.cur.sums[wireK]''',1)
a='''if k < len(p.cur.data) {
			data, err = p.cur.data[k], p.cur.errs[k]'''
assert f.count(a)==1
f=f.replace(a,'''if wireK<len(p.cur.data){
   data,err=p.cur.data[wireK],p.cur.errs[wireK]''',1)
f=f.replace('bytes    int64      // logical bytes','bytes    int64      // scheduling charge: one chunk when references share a buffer')
f=f.replace('t.bytes = pl.offset - start','t.bytes=pl.offset-start\n if t.repeat{t.bytes=p.m.length(i)}')
sys.stdout.write(s[:i]+f+s[j:])
