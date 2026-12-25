import re,sys,statistics as s
d={}
for l in open(sys.argv[1]):
 if 'masked1171 name=' not in l:continue
 a=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()));k=a['name'];d.setdefault(k,{}).setdefault(a['candidate'],[]).append([int(a[i]) for i in ['cpu','wall','hash_cpu','hash_wall','alloc']])
for k,v in d.items():
 a,b=v['false'],v['true']
 print(k,'CPU phase ms',round(s.median(x[2] for x in a)/1e6,2),round(s.median(x[2] for x in b)/1e6,2),'whole ms',round(s.median(x[0] for x in a)/1e6,2),round(s.median(x[0] for x in b)/1e6,2),'paired CPU/wall/hashCPU/hashWall/alloc ratio',*[round(s.median(b[i][j]/a[i][j] for i in range(len(a))),3) for j in range(5)])
