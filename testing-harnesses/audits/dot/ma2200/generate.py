from pathlib import Path
import sys, subprocess
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2195/generate.py',str(p)],check=True)
s=p.read_text()
sig='func (p *remotePlan) add(b *remoteBody, off, end int64) {'
assert s.count(sig)==1
extra='''type ma2200Interval struct {key string; lo,hi int64}
var ma2200Track atomic.Bool
var ma2200Plan struct {sync.Mutex;items []ma2200Interval}

'''
s=s.replace(sig,extra+sig+'''
 if ma2200Track.Load() {
  ma2200Plan.Lock()
  ma2200Plan.items=append(ma2200Plan.items,ma2200Interval{b.side.Key,b.side.Offset+off,b.side.Offset+end})
  ma2200Plan.Unlock()
 }''')
p.write_text(s)
