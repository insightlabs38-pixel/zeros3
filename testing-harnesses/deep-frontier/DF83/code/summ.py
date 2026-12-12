import json,collections,sys
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    j=json.loads(l); d[(j['bin'],j['arm'])].append(j)
for k,v in d.items():
    med=lambda f: sorted(x[f] for x in v)[len(v)//2]
    fg=[x for x in d.get((k[0],'idle'),[])] or d[('base','idle')]
    fgrate=sorted(x['cpu_ms']/x['wall_ms'] for x in fg)[len(fg)//2]
    print(k, len(v), 'wall',med('wall_ms'),'passcpu~',round(med('cpu_ms')-fgrate*med('wall_ms')),'put_p99',med('put_p99_us'),'put_p999',med('put_p999_us'),'get_p99',med('get_p99_us'),'gets',med('gets'),'phys',med('phys'), 'p99s',[x['put_p99_us'] for x in v])
