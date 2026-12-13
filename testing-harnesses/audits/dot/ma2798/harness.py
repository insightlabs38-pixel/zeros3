from pathlib import Path
import sys
for src,dst in zip(sys.argv[1::2],sys.argv[2::2]):
    s=Path(src).read_text()
    s=s.replace('TestMA2791','TestMA2798').replace('"MA2791 shape=','"MA2798 shape=')
    s=s.replace('jobs := ma2791Jobs.Load()','').replace('j := ma2791Jobs.Load()','').replace('jobs = j','')
    s=s.replace('jobs=%d trace=%t ','').replace('ma2791Jobs.Load()-jobs, ma2791PrefetchTrace, ','').replace('j-jobs, ma2791PrefetchTrace, ','')
    s=s.replace('MA2791_PREFETCH','MA2798_MODE').replace('MA2791_PAIR','MA2798_PAIR')
    assert 'ma2791' not in s
    Path(dst).write_text(s)
