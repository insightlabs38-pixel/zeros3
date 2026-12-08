from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (s *Store) AuthorityOptimize(')
b=s.index('const authorityMemo',a)
t=s[a:b]
old='''\tvar ms runtime.MemStats
\truntime.GC()
\truntime.ReadMemStats(&ms)
\trep.HeapMiB = int(ms.HeapAlloc >> 20) // live: the graph, its options and the caches are still referenced'''
new='''    var ms runtime.MemStats
    if hook:=testOptSample686;hook==nil {
        runtime.GC()
        runtime.ReadMemStats(&ms)
    } else {
        hook(g,&ms)
    }
    rep.HeapMiB = int(ms.HeapAlloc >> 20)'''
assert t.count(old)==1
Path(argv[2]).write_text(s[:a]+'var testOptSample686 func(*rgGraph,*runtime.MemStats)\n\n'+t.replace(old,new)+s[b:])
