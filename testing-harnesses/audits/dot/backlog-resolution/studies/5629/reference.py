import sys,pathlib,hashlib,base64,random,collections,struct
import pyoxigraph as ox
# Use only exact producer/typed term functions from preceding published study.
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parents[1]/'5602'))
# Avoid executing 5602's experiment by loading definitions before its main loops.
ns={}
source=(pathlib.Path(__file__).resolve().parents[1]/'5602'/'reference.py').read_text()
exec(source.split('pool=[];tot=')[0],ns)
root=pathlib.Path(sys.argv[1]);oxparse=ns['oxparse'];datasets=ns['datasets']
R='urn:zeros3:role:rdf12:1:'
P='urn:zeros3:primitive:rdf12:1:'
K=ox.NamedNode(R+'kind')
S=ox.NamedNode(R+'subject');PR=ox.NamedNode(R+'predicate');O=ox.NamedNode(R+'object');G=ox.NamedNode(R+'graph')
kinds={x:ox.NamedNode(R+x) for x in ('blank','triple','quad','default')}
def atom(x):
 b=x[0].encode()+b''.join(struct.pack('>I',len(t.encode()))+t.encode() for t in x[1:])
 return ox.NamedNode(P+base64.urlsafe_b64encode(b).decode().rstrip('='))
def unatom(node):
 if not node.value.startswith(P):raise ValueError('not primitive')
 st=node.value[len(P):];b=base64.urlsafe_b64decode(st+'='*(-len(st)%4));k=chr(b[0]);b=b[1:]
 fields=[]
 for _ in range({'I':1,'L':4}[k]):
  if len(b)<4:raise ValueError('short')
  n=int.from_bytes(b[:4],'big');b=b[4:];assert len(b)>=n;fields.append(b[:n].decode());b=b[n:]
 if b:raise ValueError('trailing')
 t=(k,*fields);assert atom(t).value==node.value
 return t
# Each complete abstract graph generates exactly one typed helper per unique
# triple term, one blank helper per original blank identity, and one assertion
# helper per distinct quad. No original user IRI is emitted as a role predicate.
def transform(quads,seed):
 rng=random.Random(seed);rows=list(quads);rng.shuffle(rows);nodes={};out=[];seq=0
 def fresh():
  nonlocal seq;seq+=1;return ox.BlankNode('z'+str(seed)+'_'+str(seq))
 def put(x,p,y):out.append(ox.Quad(x,p,y))
 def term(x):
  if x is None:return kinds['default']
  k=x[0]
  if k in ('I','L'):return atom(x)
  if x in nodes:return nodes[x]
  z=fresh();nodes[x]=z
  if k=='B':put(z,K,kinds['blank'])
  elif k=='T':
   put(z,K,kinds['triple'])
   for p,t in zip((S,PR,O),x[1:]):put(z,p,term(t))
  else:raise ValueError(k)
  return z
 for row in rows:
  q=fresh();put(q,K,kinds['quad'])
  for p,t in zip((S,PR,O,G),row):put(q,p,term(t))
 return ox.Dataset(out)
def decode(ds):
 by=collections.defaultdict(dict)
 for q in ds:
  if not isinstance(q.subject,ox.BlankNode) or not isinstance(q.graph_name,ox.DefaultGraph) or q.predicate not in (K,S,PR,O,G):raise ValueError('role shape')
  p=by[q.subject]
  if q.predicate in p:raise ValueError('duplicate role')
  p[q.predicate]=q.object
 memo={};seen=set()
 def t(v,stack=()):
  if isinstance(v,ox.NamedNode):
   if v==kinds['default']:return None
   return unatom(v)
  if not isinstance(v,ox.BlankNode) or v in stack or len(stack)>128:raise ValueError('cycle or type')
  if v in memo:return memo[v]
  z=by[v];k=z.get(K);seen.add(v)
  if k==kinds['blank'] and set(z)=={K}:r=('B',v.value)
  elif k==kinds['triple'] and set(z)=={K,S,PR,O}:
   a,b,c=(t(z[p],stack+(v,)) for p in (S,PR,O));assert a[0] in ('I','B') and b[0]=='I' and c is not None;r=('T',a,b,c)
  else:raise ValueError('role term')
  memo[v]=r;return r
 out=set()
 for v,z in by.items():
  if z.get(K)==kinds['quad']:
   if set(z)!={K,S,PR,O,G}:raise ValueError('quad roles')
   seen.add(v);a,b,c,d=(t(z[p]) for p in (S,PR,O,G))
   assert a[0] in ('I','B') and b[0]=='I' and c is not None and (d is None or d[0] in ('I','B'))
   out.add((a,b,c,d))
 if len(seen)!=len(by):raise ValueError('unreachable role node')
 return out
def digest(ds):
 ds.canonicalize(ox.CanonicalizationAlgorithm.RDFC_1_0)
 return hashlib.sha256('\n'.join(sorted(map(str,ds))).encode()).hexdigest()
def rename(q,seed):
 b=set()
 def collect(x):
  if x is None:return
  if x[0]=='B':b.add(x[1])
  elif x[0]=='T':
   for t in x[1:]:collect(t)
 for row in q:
  for x in row:collect(x)
 rng=random.Random(seed);labels=sorted(b);new=list(range(len(labels)));rng.shuffle(new);m=dict(zip(labels,('alternate_'+str(seed)+'_'+str(x) for x in new)))
 def change(x):
  if x is None:return x
  if x[0]=='B':return ('B',m[x[1]])
  if x[0]=='T':return ('T',*(change(a) for a in x[1:]))
  return x
 return {tuple(change(x) for x in row) for row in q}
def main():
 count=variants=noniso=terms=blank=0
 for sub in ['rdf-n-triples/syntax','rdf-n-quads/syntax','rdf-n-triples/c14n']:
  for name,typ,result,d in datasets(sub):
   if 'Negative' in typ:continue
   try:q=oxparse((d/name).read_bytes(),name.endswith('.nq'))
   except Exception:continue
   if not any(x is not None and x[0] in ('T','B') for row in q for x in row):continue
   count+=1;ds=transform(q,1);h=digest(ds);original=len(q)
   restored=decode(ds);assert len(restored)==original and digest(transform(restored,9))==h
   for rep in range(8):
    ds2=transform(rename(q,rep+123),rep+17);assert digest(ds2)==h;variants+=1
   # Non-isomorphic control: add distinct assertion, never an implicit triple.
   u=(('I','urn:zs:comparison:new-s'),('I','urn:zs:comparison:new-p'),('I','urn:zs:comparison:new-o'),None)
   assert u not in q and digest(transform(q|{u},99))!=h;noniso+=1
   print(name,'asserted',original,'roleQuads',len(ds),'digest',h,'exact=yes')
 print('summary',count,'renamedVariants',variants,'nonisomorphic',noniso)
if __name__=='__main__':main()
