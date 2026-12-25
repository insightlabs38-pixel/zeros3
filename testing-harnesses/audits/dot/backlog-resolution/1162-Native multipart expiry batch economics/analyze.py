import sys,re,statistics as s
d={}
for l in open(sys.argv[1]):
 m=re.search(r'expiry1162 form="([^"]*)" count=(\d+) rot=(\d+) cap=(\d+) completed=(\d+) sync_callbacks=(\d+) cpu=(\d+) wall=(\d+) alloc=(\d+)',l)
 if m:
  form,count,rot,cap,completed,sync,cpu,wall,alloc=m.groups();d.setdefault((form or 'ordinary',count),{}).setdefault(cap,[]).append(tuple(map(int,[completed,sync,cpu,wall,alloc])))
for k,v in d.items():
 print(k,*[(c,[round(s.median(x[i] for x in a)/(1e6 if i in (2,3) else 1),3) for i in range(5)]) for c,a in sorted(v.items())])
