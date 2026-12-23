import sys,collections
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    p=l.split(); d[p[1],p[3],p[0]].append((float(p[7]),float(p[9]),float(p[11])))
arms=sorted({k[2] for k in d}); 
print("%-20s %-9s | mean us %s | p50 | p90"%("family","read"," / ".join(arms)))
for f in dict.fromkeys(k[0] for k in d):
    for m in ("first4K","firstall","scan","warm4K"):
        a=[[sum(x[i] for x in d[f,m,r])/len(d[f,m,r]) for i in range(3)] for r in arms]
        print("%-20s %-9s | "%(f,m)+" | ".join("%7.0f %7.0f %.2f"%(a[0][i],a[1][i],a[1][i]/a[0][i]) for i in range(3)))
