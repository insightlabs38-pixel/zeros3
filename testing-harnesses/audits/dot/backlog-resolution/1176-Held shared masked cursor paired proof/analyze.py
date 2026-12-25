import sys,re,statistics as s
d={}
for l in open(sys.argv[1]):
 if 'masked1176 name=' not in l:continue
 a=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()));d.setdefault(a['name'],{}).setdefault(a['candidate'],{})[int(a['rot'])]=[int(a[k]) for k in ['cpu','wall','hash_cpu','hash_wall','alloc']]
for k,v in d.items():
 a,b=v['false'],v['true'];z=sorted(set(a)&set(b));print(k,'paired CPU/wall/hashCPU/hashWall/alloc',*[round(s.median(b[i][j]/a[i][j] for i in z),3) for j in range(5)],'whole wins',sum(b[i][0]<a[i][0] for i in z),'hash wins',sum(b[i][2]<a[i][2] for i in z))
