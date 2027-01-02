# Postings that a real day changes, by how an element is named: its place, nothing, or a key of it.
import sys,json
def load(f): return {k['k']:k['v'] for k in map(json.loads,open(f))}
def P(d,how):
    o=set()
    for a in ('depends','recommends','provides','breaks'):
        for i,g in enumerate(d.get(a,[])):
            for j,e in enumerate(g['any']):
                t=(a,e['name'],e.get('op'),e.get('version'))
                o.add(t+((i,j) if how=='place' else () if how=='none' else (e['name'],sum(1 for h in d[a][:i] for x in h['any'] if x['name']==e['name']))))
    return o
days=[load(f) for f in sys.argv[1:]]
for how in ('place','none','key'):
    r=[]
    for a,b in zip(days,days[1:]): r.append(sum(len(P(a.get(k,{}),how)^P(b.get(k,{}),how)) for k in a.keys()|b.keys() if a.get(k)!=b.get(k)))
    print(how,r,sum(r))
print('changed docs',[sum(a.get(k)!=b.get(k) for k in a.keys()|b.keys()) for a,b in zip(days,days[1:])])
