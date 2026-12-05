"""Convert exact byte/request traces into illustrative break-evens, never measured network latencies."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import re

trace=defaultdict(list)
for line in Path('raw/tail.txt').read_text().splitlines():
    m=re.search(r'tail (\S+) size=(\d+) meta=(\d+) win=(\d+) calls=(\d+) bytes=(\d+) excess=(\d+)',line)
    if m:
        name,*x=m.groups()
        trace[name].append(tuple(map(int,x)))
print('dataset\twindow\tcalls\tbytes\toverfetch\tbreak_even_at_100MBps_ms\tlocal_15us_3GBps_ms\tremote_8ms_125MBps_ms')
for name,rows in sorted(trace.items()):
    meta=rows[0][1]
    policies=[(0,3,meta+12,0)]+[x[2:] for x in rows]
    for w,c,b,ex in policies:
        marginal=ex/(100000* (3-c)) if c<3 else float('inf')
        print(name,w,c,b,ex,f'{marginal:.6f}',f'{c*.015+b/3000000:.6f}',f'{c*8+b/125000:.6f}',sep='\t')
