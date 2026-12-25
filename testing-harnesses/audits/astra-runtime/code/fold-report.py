import sys
from statistics import median
print('input level arm n min_MBps median_MBps max_MBps median_CPU_ns_per_byte')
for line in open(sys.argv[1]):
    v=dict(e.split('=',1) for e in line.split() if '=' in e)
    if 'name' in v:
        name,level=v['name'],v['level']
        r={'A':[],'B':[]}
    if 'arm' in v:
        r[v['arm']].append((float(v['MBs']),int(v['cpuNS'])/int(v['bytes'])))
        if v['trial']=='7':
            for arm,rows in r.items():
                assert len(rows)==4
                rates,cpu=zip(*rows)
                print(name,level,arm,len(rows),*(f'{x:.3f}' for x in (min(rates),median(rates),max(rates),median(cpu))))
