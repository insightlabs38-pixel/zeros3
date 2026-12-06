#!/usr/bin/env python3
"""Test-only logical admission vs encoded-plus-decode backing reservation."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type pipeTask struct')
j=s.index('func (p *pipeReader) next()',i)
f=s[i:j]
a='bytes    int64      // logical bytes'
assert f.count(a)==1
f=f.replace(a,a+'\n reservation int64',1)
a='''pl.prefetchRemote(i)
			t.sums, t.locs, t.n = sums, locs, len(sums)'''
assert f.count(a)==1
f=f.replace(a,'t.sums, t.locs, t.n = sums, locs, len(sums)',1)
a='''pl.idx += t.n
		pl.offset = p.m.start(pl.idx)
		t.bytes = pl.offset - start
		p.inflight += t.bytes'''
assert f.count(a)==1
f=f.replace(a,'''if lr123Mode==3&&len(t.locs)>0{
   room:=pipeInflightBytes-p.inflight
   slots,_:=lr123Prefix(t.locs,room)
   if slots==0{
    if p.inflight>0{return}
    slots=1
   }
   t.locs,t.sums,t.n=t.locs[:slots],t.sums[:slots],slots
  }
  next:=pl.idx+t.n
  end:=p.m.start(next)
  t.bytes=end-start
  t.reservation=t.bytes
  if lr123Mode>=2&&len(t.locs)!=0{
   _,t.reservation=lr123Prefix(t.locs,1<<60)
  }
  if lr123Mode!=0 && p.inflight>0&&t.reservation>pipeInflightBytes-p.inflight{
   // A single oversized native run can make progress. Additional
   // work waits for the queued run to be consumed and released.
   return
  }
  if len(t.locs)>0{pl.prefetchRemote(i)}
  pl.idx=next
  pl.offset=end
  p.inflight+=t.reservation''',1)
a='p.inflight -= t.bytes'
assert f.count(a)==1
f=f.replace(a,'p.inflight -= t.reservation',1)

f=f.replace('inflight int64','inflight int64\n resident int64',1)
f=f.replace('if lr123Mode!=0 && p.inflight>0&&t.reservation>pipeInflightBytes-p.inflight{','if lr123Mode>0 && lr123Mode<4 && p.inflight>0&&t.reservation>pipeInflightBytes-p.inflight{')
f=f.replace('if len(t.locs)>0{pl.prefetchRemote(i)}','''if lr123Mode==4&&p.resident>0&&t.reservation>pipeInflightBytes+pipeInflightBytes/2-p.resident{return}
  if len(t.locs)>0{pl.prefetchRemote(i)}''')
f=f.replace('p.inflight+=t.reservation','''if lr123Mode==4{p.inflight+=t.bytes;p.resident+=t.reservation}else{p.inflight+=t.reservation}''')
f=f.replace('p.inflight -= t.reservation','''if lr123Mode==4{p.inflight-=t.bytes;p.resident-=t.reservation}else{p.inflight-=t.reservation}''')
funcs = """
var lr123Mode int
func lr123Prefix(locs []packLoc,budget int64)(n int,charge int64){
 inflate,extra:=0,0
 first:=locs[0]
 for _,loc:=range locs{
  stored:=int(int64(loc.off)+int64(loc.stored)-int64(first.off))+packRecordHeaderSize
  if loc.codec!=packCodecRaw{inflate+=int(loc.logical)}
  if loc.codec==packCodecNativeDict{extra+=int(loc.logical)}
  disk,_:=pipeRunClass(stored);arena,_:=pipeRunClass(inflate)
  v:=int64(disk+arena+extra)
  if v>budget{break}
  n++;charge=v
 }
 return n,charge
}
"""
sys.stdout.write(s[:i]+funcs+f+s[j:])
