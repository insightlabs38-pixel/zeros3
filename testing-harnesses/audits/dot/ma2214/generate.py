from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='func (p *remotePlan) add(b *remoteBody, off, end int64) {'
assert s.count(old)==1
p.write_text(s.replace(old,'''type ma2214Span struct{key,id string;lo,hi int64}
var ma2214Track atomic.Bool
var ma2214Plan struct{sync.Mutex;items []ma2214Span}

'''+old+'''
 if ma2214Track.Load() {
  ma2214Plan.Lock()
  ma2214Plan.items=append(ma2214Plan.items,ma2214Span{b.side.Key,b.side.ID,off,end})
  ma2214Plan.Unlock()
 }'''))
