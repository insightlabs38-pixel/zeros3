import collections,re,statistics,sys
d=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    if 'MA4312 list ' not in line:continue
    r=dict(re.findall(r'(\w+)=([\w.-]+)',line)); k=r['shape'],r['warm']
    d[k][int(r['round']),int(r['arm'])]=r
for k,v in d.items():
    n=len(v)//2
    med=lambda a,m:statistics.median(int(v[i,a][m]) for i in range(n))
    wins=sum(int(v[i,1]['cpu_ns'])<int(v[i,0]['cpu_ns']) for i in range(n))
    print(*k,'CPU ms',*(round(med(a,'cpu_ns')/1e6,3) for a in (0,1)),f'{wins}/{n}','B',*(int(med(a,'alloc')) for a in (0,1)))
