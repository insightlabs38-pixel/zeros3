"""Actual RIEGL packet fetch economics; logical byte/read counts, not disk latency."""
import collections,hashlib,json,pathlib,random,sys
m=json.loads(pathlib.Path('studies/4263/out/result.json').read_text())
w=(pathlib.Path(sys.argv[1])/m['wdp']['file']).read_bytes()
assert hashlib.sha256(w).hexdigest()==m['wdp']['sha']
rows=m['rows'];rng=random.Random(4265)
def panel(name,ids):
    refs=[(rows[i]['offset'],rows[i]['size']) for i in ids]
    want=[w[a:a+z] for a,z in refs]
    assert all(hashlib.sha256(b).hexdigest()==rows[i]['packetSHA'] for i,b in zip(ids,want))
    unique=sorted(set(refs))
    results=[]
    for gap in [0,64,512,4096]:
        spans=[]
        for a,z in unique:
            e=a+z
            if spans and a<=spans[-1][1]+gap and max(spans[-1][1],e)-spans[-1][0]<=16384:
                spans[-1][1]=max(spans[-1][1],e)
            else:spans.append([a,e])
        by={}
        j=0
        for a,z in unique:
            while spans[j][1]<a+z:j+=1
            st,en=spans[j];assert st<=a and a+z<=en
            by[a,z]=w[st:en][a-st:a-st+z]
        got=[by[x] for x in refs];assert got==want
        results.append(dict(gap=gap,calls=len(spans),bodyBytes=sum(e-a for a,e in spans)))
    return dict(name=name,requests=len(ids),unique=len(unique),scalarBytes=sum(z for a,z in refs),uniqueBytes=sum(z for a,z in unique),ordinals=ids,resultSHA=hashlib.sha256(b''.join(want)).hexdigest(),arms=results)
n=len(rows);panels=[]
for count in (8,64,512,n):
    ids=list(range(count));panels.append(panel('first'+str(count),ids))
    if count==n:continue
    panels.append(panel('random'+str(count),rng.sample(range(n),count)))
    panels.append(panel('repeat'+str(count),[rng.randrange(min(16,n)) for _ in range(count)]))
    start=rng.randrange(n-count+1);panels.append(panel('window'+str(count),list(range(start,start+count))))
print(json.dumps(dict(source=m['wdp']['sha'],packetRows=n,panels=panels),separators=(',',':')))
