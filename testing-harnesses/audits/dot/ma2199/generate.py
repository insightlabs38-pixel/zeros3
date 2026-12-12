from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *remoteDiskCache) put(');z=s.index('// drop clears page',a);q=s[a:z]
sig='func (c *remoteDiskCache) put(name string, idx int64, data []byte) {'
assert q.count(sig)==1
q=q.replace(sig,'''func (c *remoteDiskCache) put(name string, idx int64, data []byte) {
 c.putScratch(name,idx,data,nil)
}

func (c *remoteDiskCache) putScratch(name string, idx int64, data []byte, local *[]byte) {''')
old='buf := make([]byte, len(data)+8)'
assert q.count(old)==1
q=q.replace(old,'''var buf []byte
 if ma2199Mode.Load()==1 && len(data)<=ma2199ScratchBytes {
  scratch:=ma2199Pool.Get().(*[ma2199ScratchBytes+8]byte)
  defer ma2199Pool.Put(scratch)
  buf=scratch[:len(data)+8]
 } else if ma2199Mode.Load()==2 && local!=nil {
  n:=len(data)+8
  if cap(*local)<n {*local=make([]byte,n)}
  buf=(*local)[:n]
 } else {buf=make([]byte,len(data)+8)}''')
extras='''const ma2199ScratchBytes = 16<<10
var ma2199Mode atomic.Int32
var ma2199Pool = sync.Pool{New:func()any{return new([ma2199ScratchBytes+8]byte)}}

'''
s=s[:a]+extras+q+s[z:]
needle='var done []*remotePage'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n var scratch []byte')
needle='r.disk.put(name, idx, p.data)'
assert s.count(needle)==1
s=s.replace(needle,'r.disk.putScratch(name,idx,p.data,&scratch)')
needle='done := 0 // pages are published as they arrive, so a reader need not wait for the whole GET'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n var scratch []byte')
needle='r.disk.put(name, run[i].k.idx, run[i].data)'
assert s.count(needle)==1
s=s.replace(needle,'r.disk.putScratch(name,run[i].k.idx,run[i].data,&scratch)')
p.write_text(s)
