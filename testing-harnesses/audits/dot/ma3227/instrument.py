from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
needle='\t\ts.mu.Lock()\n\t\tdefer s.mu.Unlock()'
assert s.count(needle)==1
s=s.replace(needle,'''\t\ts.mu.Lock()
        lockStart:=time.Now()
        defer func(){ma3227Held=time.Since(lockStart).Nanoseconds();s.mu.Unlock()}()''')
b.write_text(s)
