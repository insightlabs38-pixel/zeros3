import collections,sys,statistics
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'clrmask1186 file=' in l:
  r=dict(x.split('=',1) for x in l.split('clrmask1186 ',1)[1].split());d[r['file'],int(r['rot'])][int(r['arm'])]=r
assert len(d)==35 and all(len(v)==2 for v in d.values())
for n in sorted({a for a,b in d}):
 z=[v for (a,b),v in d.items() if a==n and b>=0];r=d[n,-1]
 assert all(r[0][k]==r[1][k] for k in ('canonical','original','calls','bytes','readsha'))
 assert len(z)==6
 print(n,'med CPU,wall,phaseCPU,phasewall,allocation',*[round(statistics.median(int(v[1][f])/max(1,int(v[0][f])) for v in z),3)for f in ('cpu_ns','wall_ns','phase_cpu','phase_wall','alloc')],'whole wins',sum(int(v[1]['cpu_ns'])<int(v[0]['cpu_ns']) for v in z),'phase wins',sum(int(v[1]['phase_cpu'])<int(v[0]['phase_cpu']) for v in z))
