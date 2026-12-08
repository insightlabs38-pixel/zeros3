from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('type remoteDiskCache struct')
b=s.index('// ---- remote bodies',a)
t=s[a:b]
def e(x,y):
 global t
 assert t.count(x)==1,(x,t.count(x))
 t=t.replace(x,y)
e('type remoteDiskFile struct {','type remoteDiskFile struct {\n heat335 map[int64]receiptPage335')
e('c.stats.DiskHits.Add(1)','''if punch335 {
        c.mu.Lock()
        if !c.closed && c.files[name]==f && f.f==fh {
            if p,ok:=f.heat335[idx];ok {
                c.clock++
                p.age=c.clock
                f.heat335[idx]=p
            }
        }
        c.mu.Unlock()
    }
    c.stats.DiskHits.Add(1)''')
e('''c.evictTo(name, min(c.limit*9/10, c.limit-reserve-c.pending660))''','''target:=min(c.limit*9/10,c.limit-reserve-c.pending660)
        if punch335 {
            // Keep this experiment bounded; ordinary whole-file eviction is
            // the fallback when we have no cheap known old page to reclaim.
            c.reclaim335(name,idx,target)
        }
        c.evictTo(name,target)''')
e('''\tf.writing660 = false
\tif err == nil {
\t\tc.stats.DiskWrites.Add(1)
\t}
}''','''\tf.writing660 = false
    if err == nil {
        if punch335 {
            if f.heat335==nil {f.heat335=map[int64]receiptPage335{}}
            c.clock++
            f.heat335[idx]=receiptPage335{c.clock,int64(len(data))}
        }
        c.stats.DiskWrites.Add(1)
    }
}''')
# A stale heat entry may denote an invalidated resident extent, still
# reclaimable and charged; no network or persisted format changes.
extra=Path(argv[3]).read_text()
s=s[:a]+t+extra+s[b:]
Path(argv[2]).write_text(s)
