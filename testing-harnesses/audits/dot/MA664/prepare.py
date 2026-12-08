from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (c *remoteDiskCache) putConcurrentReceipts660')
b=s.index('// put stores page',a)
t=s[a:b]
def edit(old,new):
 global t
 assert t.count(old)==1,(old,t.count(old))
 t=t.replace(old,new)
# Private fault seams are for the controlled research variant only.
edit('if reserve > c.limit || !cacheSpare(c.dir, reserve) {','''if reserve > c.limit {
        c.stats.DiskSkips.Add(1)
        return
    }
    if !cacheSpare664(c.dir, reserve) {
        c.mu.Lock()
        if c.closed || c.files[name] != f || f.f != fh {
            c.mu.Unlock()
            return
        }
        c.evictTo(name, c.used/2)
        c.mu.Unlock()
    }
    if !cacheSpare664(c.dir, reserve) {''')
# Avoid a second syscall on the common path: only check a second time after eviction.
edit('''    }
    if !cacheSpare664(c.dir, reserve) {
\t\tc.stats.DiskSkips.Add(1)
\t\treturn
\t}''','''        if !cacheSpare664(c.dir, reserve) {
            c.stats.DiskSkips.Add(1)
            return
        }
    }''')
edit('if !cacheSpare664(c.dir, reserve) {\n        c.mu.Lock()', '''if !cacheSpare664(c.dir, reserve) {
        c.mu.Lock()''')
edit('_, err := fh.WriteAt(buf, off)','_, err := cacheWrite664(fh, buf, off)')
edit('if info, e := fh.Stat(); e == nil {','if info, e := cacheStat664(fh); e == nil {')
pre='''var cacheSpare664 = cacheSpare
var cacheWrite664 = (*os.File).WriteAt
var cacheStat664 = (*os.File).Stat

'''
Path(argv[2]).write_text(s[:a]+pre+t+s[b:])
