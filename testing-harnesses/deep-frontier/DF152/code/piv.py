import re,sys
d={};arms=[]
for l in open(sys.argv[1]):
    f,a=l.split()[:2]
    if a not in arms: arms.append(a)
    m=re.search(r'canon +(\d+)',l); q=re.search(r'cdc +(\d+) plan +(\d+) KB \| sparse +([\d.]+) -> +([\d.]+) \w+ whole +([\d.]+) -> +([\d.]+)',l); n=re.search(r'deltas +(\d+)',l); s=re.search(r'search ([\d.]+) all ([\d.]+)',l); o=re.search(r'(\d+) obj',l)
    d[f,a]=(int(m[1]),)+((int(q[1]),int(q[2]),float(q[4]),float(q[6]),int(n[1]),float(s[1]),float(s[2])) if q else ())+(int(o[1]),)
arms.sort(key=lambda a:(a!='cdc',a))
print('%-18s'%'canon(model) d=deltas sp/wh ms','  '.join('%-34s'%a for a in arms)); T={a:[0,0,0,0,0] for a in arms}
for f in sorted({k[0] for k in d}):
    r=[]
    for a in arms:
        x=d.get((f,a))
        if not x: r.append('-'); continue
        T[a][0]+=x[0]
        if len(x)>2:
            r.append('%5d (%5d/%5d) d%-3d %5.2f %6.2f'%(x[0],x[2],x[1],x[5],x[3],x[4])); T[a][1]+=x[2];T[a][2]+=x[3]*x[-1];T[a][3]+=x[4]*x[-1];T[a][4]+=x[6]
        else: r.append('%5d'%x[0])
    print('%-18s'%f,'  '.join('%-34s'%y for y in r))
print('%-18s'%'TOTAL','  '.join('%-34s'%('%5d (%5d) reads %.0f/%.0f s%.1f'%tuple(T[a])) for a in arms))
