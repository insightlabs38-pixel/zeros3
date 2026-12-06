#!/usr/bin/env python3
"""Test one verified chunk for adjacent identical manifest references."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type pipeTask struct')
j=s.index('// finish stops the reader',i)
f=s[i:j]
f=f.replace('first, n int','repeat bool\n first, n int',1)
f=f.replace('type pipeReader struct {','type pipeReader struct {\n lr124Started atomic.Int64',1)
a='''t := &pipeTask{first: i, n: 1, done: make(chan struct{})}
		if sums, locs, ok := pl.planOnly(i, p.m.sum(i), start); ok {'''
assert f.count(a)==1
f=f.replace(a,'''t := &pipeTask{first:i,n:1,done:make(chan struct{})}
  sum:=p.m.sum(i)
  if lr124RunRepeat{
   width:=p.m.length(i)
   if width>0{
    bound:=max(1,min(int64(64),(pipeInflightBytes-p.inflight)/width))
    for int64(t.n)<bound&&i+t.n<p.m.chunkCount()&&p.m.start(i+t.n)<=p.rng.end{
     at:=i+t.n
     if p.m.length(at)!=width||p.m.sum(at)!=sum{break}
     t.n++
    }
   }
  }
  if t.n>1{
   t.repeat=true
   t.sums=[][32]byte{sum}
  }else if sums, locs, ok := pl.planOnly(i,sum,start); ok {''',1)
a='if t.locs == nil {\n\t\tdata, err := p.s.casRead'
assert f.count(a)==1
f=f.replace(a,'p.lr124Started.Add(1)\n '+a,1)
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
f=f.replace('if lr124RunRepeat{','if lr124RunMode!=0{')
f=f.replace('t.bytes = pl.offset - start','t.bytes=pl.offset-start\n if t.repeat&&lr124RunMode==2{t.bytes=p.m.length(i)}')
sys.stdout.write(s[:i]+'var lr124RunMode int\n\n'+f+s[j:])
