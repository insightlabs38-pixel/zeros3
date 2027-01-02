import rdflib,sys,random,time
from rdflib.compare import to_isomorphic,graph_diff
def load(f):
    d=rdflib.Dataset(); d.parse(f,format='nquads'); return {str(g.identifier):g for g in d.graphs()}
a,b=load('lake.nq'),load('lake.out.nq'); random.seed(1); t=time.time(); seen=0;low=0
def lower(g):
    h=rdflib.Graph()
    for s,p,o in g:
        if isinstance(o,rdflib.Literal) and o.language: o=rdflib.Literal(str(o),lang=o.language.lower())
        h.add((s,p,o))
    return h
def norm(g):
    h=rdflib.Graph()
    for t3 in g: h.add(t3)
    return h
bad=[];n=0
for k in random.sample(sorted(a),2000):
    if len(a[k])>400: continue
    n+=1
    x,y=norm(a[k]),norm(b[k])
    if to_isomorphic(x).internal_hash()!=to_isomorphic(y).internal_hash():
        same=to_isomorphic(lower(x)).internal_hash()==to_isomorphic(lower(y)).internal_hash()
        bad.append((k,len(x),same))
    if time.time()-t>60: break
print(n,'compared; differ',len(bad),'equal once tags are in lower case',sum(z[2] for z in bad)); print([z for z in bad if not z[2]][:5])
for k,_,s in bad:
    if not s:
        x,y=norm(a[k]),norm(b[k]); g=lambda z:sorted(str(o.n3()) for _,_,o in z if isinstance(o,rdflib.Literal)); gx,gy=g(x),g(y); print(k,len(x),len(y),[ (p,q) for p,q in zip(gx,gy) if p!=q][:3])
        # does RDFLib call a graph the same as itself with shuffled blank names?
        h=rdflib.Graph(); m={}
        for t3 in x: h.add(tuple(m.setdefault(z,rdflib.BNode()) if isinstance(z,rdflib.BNode) else z for z in t3))
        print('  the same graph with other names for its nodes:',to_isomorphic(x).internal_hash()==to_isomorphic(h).internal_hash())
