from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *remoteDiskCache) put('); z=s.index('// drop clears page',a);q=s[a:z]
old='buf := make([]byte, len(data)+8)'
assert q.count(old)==1
q=q.replace(old,'''var buf []byte
 if ma2196PoolOn.Load() && len(data)<=ma2196ScratchBytes {
  scratch:=ma2196Pool.Get().(*[ma2196ScratchBytes+8]byte)
  defer ma2196Pool.Put(scratch)
  buf=scratch[:len(data)+8]
 } else {buf=make([]byte,len(data)+8)}''')
p.write_text(s[:a]+'''const ma2196ScratchBytes = 16<<10
var ma2196PoolOn atomic.Bool
var ma2196Pool = sync.Pool{New:func()any{return new([ma2196ScratchBytes+8]byte)}}

'''+q+s[z:])
