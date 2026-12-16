import collections,re,statistics,sys
d=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    if 'MA4314 list ' not in line: continue
    r=dict(re.findall(r'(\w+)=([\w.-]+)',line));k=r['shape'],r['warm']
    d[k][int(r['round']),int(r['arm'])]=r
for k,v in d.items():
    n=len(v)//3
    med=lambda a,m:statistics.median(int(v[i,a][m]) for i in range(n))
    wins=lambda a:sum(int(v[i,a]['cpu_ns'])<int(v[i,0]['cpu_ns']) for i in range(n))
    print(*k,'CPU ms',*(round(med(a,'cpu_ns')/1e6,3) for a in range(3)),f'full {wins(1)}/{n}, guard {wins(2)}/{n}','B alloc',*(int(med(a,'alloc')) for a in range(3)),'batched',*(int(med(a,'batched')) for a in range(3)))
