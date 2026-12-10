import sys,re,csv
src=open(sys.argv[1]).read().split('\n')
# sections from source map
secs=[]
for l in src[83:160]:
    m=re.match(r'//\s+(\d+)\s+(.*)',l)
    if m: secs.append((int(m.group(1)),m.group(2)))
secs.sort()
def sec(line):
    t=secs[0]
    for s in secs:
        if s[0]<=line: t=s
    return t
rows=list(csv.DictReader(open(sys.argv[2]),delimiter='\t'))
agg={}
dead=[];testonly=[]
for r in rows:
    if r['kind']!='func': continue
    s=sec(int(r['start']))
    a=agg.setdefault(s,[0,0,0,0,0,0])
    n=int(r['lines'])
    a[0]+=n;a[1]+=1
    if r['prodlive']=='true': a[2]+=n
    elif r['testref']=='true': a[3]+=n; testonly.append((n,r['name'],r['start'],s[0]))
    else: a[4]+=n; dead.append((n,r['name'],r['start'],s[0]))
print("start\tfunclines\tfuncs\tprodlive\ttestonly\tunref\tsection")
T=[0]*5
for s in sorted(agg):
    a=agg[s]; print(f"{s[0]}\t{a[0]}\t{a[1]}\t{a[2]}\t{a[3]}\t{a[4]}\t{s[1][:70]}")
    for i in range(5): T[i]+=a[i]
print("TOTAL\t"+"\t".join(map(str,T)))
open(sys.argv[3],'w').write("lines\tname\tstart\tsection\n"+"\n".join("\t".join(map(str,x)) for x in sorted(dead,reverse=True)))
open(sys.argv[4],'w').write("lines\tname\tstart\tsection\n"+"\n".join("\t".join(map(str,x)) for x in sorted(testonly,reverse=True)))
