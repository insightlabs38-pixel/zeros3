import sys,pathlib,re,statistics,json,collections,hashlib
p,q=map(pathlib.Path,sys.argv[1:]);a,b=p.read_text(),q.read_text();pat=r'group=(\S+) paired rep=(\d+) compact=(true|false) candidates=(\d+) allocation=(\d+) wallNS=(\d+)'
def parse(s):return {(g,int(rep),m):(int(c),int(al),int(t)) for g,rep,m,c,al,t in re.findall(pat,s)}
x,y=parse(a),parse(b);assert x.keys()==y.keys() and x;assert all(x[k][0]==y[k][0] for k in x);out=[]
for g in sorted({k[0] for k in x}):
 r=[v for v in range(7) if (g,v,'false') in x];assert all((g,i,'true') in x for i in r)
 def mode(z,m,k):return statistics.median([z[g,i,m][k] for i in r])
 for z in (x,y):assert all(z[g,i,'false'][0]==z[g,i,'true'][0] for i in r)
 out.append(dict(group=g,pairs=len(r),candidates=x[g,r[0],'false'][0],stockAlloc=[mode(z,'false',1) for z in (x,y)],compactAlloc=[mode(z,'true',1) for z in (x,y)],stockMedianNS=[mode(z,'false',2) for z in (x,y)],compactMedianNS=[mode(z,'true',2) for z in (x,y)]))
print(json.dumps(dict(firstSHA256=hashlib.sha256(p.read_bytes()).hexdigest(),secondSHA256=hashlib.sha256(q.read_bytes()).hexdigest(),candidateCountsExact=True,groups=out),sort_keys=True,separators=(',',':')))
