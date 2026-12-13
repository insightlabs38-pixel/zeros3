from pathlib import Path
import subprocess
import sys
s=Path(sys.argv[1]).read_text().replace('MA2746','MA2760')
if 'HealthyGroups' in s:
 a='first, e := s.agCompact(false)'
 assert a in s
 s=s.replace('runtime.GC()', 'ma2760SelectNS.Store(0)\n\truntime.GC()',1)
 s=s.replace('alloc=%d",','alloc=%d select_ns=%d",')
 s=s.replace('b.TotalAlloc-a.TotalAlloc)','b.TotalAlloc-a.TotalAlloc,ma2760SelectNS.Load())')
else:
 s=s.replace('sha256=%x",','select_ns=%d sha256=%x",')
 s=s.replace('rep.TombsDropped, h.Sum(nil))','rep.TombsDropped,ma2760SelectNS.Load(), h.Sum(nil))')
 assert 'rep.TombsDropped,ma2760SelectNS.Load()' in s
Path(sys.argv[2]).write_text(s)
