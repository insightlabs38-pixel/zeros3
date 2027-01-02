from pathlib import Path
import hashlib,struct,json,sys,collections
import pyoxigraph as ox
import rdf_converter as cv

root=Path(sys.argv[1])
MF='http://www.w3.org/2001/sw/DataAccess/tests/test-manifest#'
RDF='http://www.w3.org/1999/02/22-rdf-syntax-ns#'
XSD='http://www.w3.org/2001/XMLSchema#'
def tup(x):
 if isinstance(x,ox.NamedNode):return ('I',x.value)
 if isinstance(x,ox.BlankNode):return ('B',x.value)
 if isinstance(x,ox.Literal):
  d=x.direction
  return ('L',x.value,x.datatype.value,(x.language or '').lower(),str(d or '').lower())
 if isinstance(x,ox.Triple):return ('T',tup(x.subject),tup(x.predicate),tup(x.object))
 if isinstance(x,ox.DefaultGraph):return None
 raise TypeError(x)
def ct(x):
 if isinstance(x,cv.IRI):return ('I',x.value)
 if isinstance(x,cv.BNode):return ('B',x.label)
 if isinstance(x,cv.Literal):
  lang=(x.lang or '').lower();dr=x.direction or ''
  return ('L',x.value,x.datatype or (RDF+'dirLangString' if dr else RDF+'langString' if lang else XSD+'string'),lang,dr)
 if isinstance(x,cv.TripleTerm):return ('T',ct(x.subject),ct(x.predicate),ct(x.object))
 if x is None:return None
 raise TypeError(x)
def oxparse(b,nq):
 a=[]
 for x in ox.parse(b,format=ox.RdfFormat.N_QUADS if nq else ox.RdfFormat.N_TRIPLES,rename_blank_nodes=False):
  a.append((tup(x.subject),tup(x.predicate),tup(x.object),tup(x.graph_name) if isinstance(x,ox.Quad) else None))
 return set(a)
def cvparse(b,nq):
 a=cv.parse_nquads(b.decode()) if nq else cv.parse_ntriples(b.decode())
 return {tuple(map(ct,q))+(None,)*(4-len(q)) for q in a}
def pack(x):
 b=x.encode();return struct.pack('>I',len(b))+b
def encflat(x,scope):
 if x[0]=='T':return b'T'+b''.join(encflat(y,scope) for y in x[1:])
 if x[0]=='B':return b'B'+pack(scope)+pack(x[1])
 return x[0].encode()+b''.join(pack(y) for y in x[1:])
class DAG:
 def __init__(self,scope):self.scope=scope;self.data={}
 def term(self,x):
  kind=x[0]
  if kind=='T':
   assert x[1][0] in ('I','B') and x[2][0]=='I'
   b=b'T'+b''.join(self.term(q) for q in x[1:])
  else:b=encflat(x,self.scope)
  h=hashlib.sha256(b).digest()
  if h in self.data:assert self.data[h]==b
  self.data[h]=b;return h
 def fromq(self,q):
  assert q[0][0] in ('I','B') and q[1][0]=='I' and (q[3] is None or q[3][0] in ('I','B'))
  return tuple(self.term(t) if t is not None else None for t in q)
 def decode(self,h,stack=()):
  if h in stack or len(stack)>128:raise ValueError('closure depth or cycle')
  b=self.data[h]
  if hashlib.sha256(b).digest()!=h:raise ValueError('identity')
  kind=chr(b[0]);b=b[1:]
  if kind=='T':
   if len(b)!=96:raise ValueError('shape')
   s,p,o=(self.decode(b[i:i+32],stack+(h,)) for i in (0,32,64))
   if s[0] not in ('I','B') or p[0]!='I':raise ValueError('kind')
   return ('T',s,p,o)
  cnt={'I':1,'B':2,'L':4}.get(kind)
  if cnt is None:raise ValueError('shape')
  out=[]
  for _ in range(cnt):
   if len(b)<4:raise ValueError('short')
   n=int.from_bytes(b[:4],'big');b=b[4:]
   if len(b)<n:raise ValueError('short value')
   out.append(b[:n].decode());b=b[n:]
  if b:raise ValueError('trailing')
  if kind=='B':
   if out.pop(0)!=self.scope:raise ValueError('blank scope')
  return (kind,*out)
 def verify(self,q):
  q2={self.fromq(x) for x in q}
  restored={tuple(self.decode(h) if h is not None else None for h in x) for x in q2}
  assert restored==q
  flat=sum(sum(len(encflat(x,self.scope)) for x in row if x is not None) for row in q)
  carrier=sum(32+len(b) for b in self.data.values())+sum(32*sum(x is not None for x in row) for row in q2)
  return len(q),len(self.data),sum(b[:1]==b'T' for b in self.data.values()),flat,carrier

def datasets(sub):
 d=root/sub;base='https://w3c.github.io/rdf-tests/rdf/rdf12/'+sub+'/'
 entries=collections.defaultdict(dict)
 for q in ox.parse(path=d/'manifest.ttl',format=ox.RdfFormat.TURTLE,base_iri=base):
  if isinstance(q.subject,ox.NamedNode) and isinstance(q.object,ox.NamedNode):
   entries[q.subject.value][q.predicate.value]=q.object.value
 for k,e in sorted(entries.items()):
  if MF+'action' not in e:continue
  typ=e.get(RDF+'type','');name=e[MF+'action'].rsplit('/',1)[-1]
  yield name,typ,e.get(MF+'result','').rsplit('/',1)[-1],d
def parse(fn,b,nq):
 try:return fn(b,nq),True
 except Exception:return None,False
pool=[];tot=collections.Counter()
for sub in ['rdf-n-triples/syntax','rdf-n-quads/syntax','rdf-n-triples/c14n']:
 for name,typ,result,d in datasets(sub):
  b=(d/name).read_bytes();nq=name.endswith('.nq');a,ok=parse(oxparse,b,nq);c,ok2=parse(cvparse,b,nq)
  expected='Negative' not in typ
  tot['fixtures']+=1;tot['oxExpected']+=ok==expected;tot['cvExpected']+=ok2==expected
  eq=ok and ok2 and a==c;tot['bothPositiveExact']+=eq
  stats=''
  if ok and expected:
   dg=DAG(sub+'/'+name);stats=str(dg.verify(a));tot['dagExact']+=1
   for t in a:
    if t[2][0]=='T':pool.append(t[2])
  if result and ok:
   v,valid=parse(oxparse,(d/result).read_bytes(),nq);tot['canonicalSemantic']+=valid and a==v
   stats+=' canonicalSemantic='+str(valid and a==v)
  print(name,'expected',expected,'ox',ok,'cv',ok2,'exactDual',eq,'dag',stats)
# Independent blank-label scope and term role checks using actual producer terms.
assert pool
d1,d2=DAG('scope-a'),DAG('scope-b')
bn=next((x for x in pool if any(t[0]=='B' for t in x[1:])),None)
if bn is not None:assert d1.term(bn)!=d2.term(bn)
# Generated reuse controls from real producer triples: distinct reifiers, repeated terms.
for n in (1,16,128,1024):
 q={ (('I',f'urn:reference:reifier:{i}'),('I',RDF+'reifies'),pool[i%len(pool)],None) for i in range(n)}
 d=DAG('reuse');print('synthetic-reuse',n,d.verify(q))
 # No implicit assertions: normalized top-level rows are exactly these reifying triples.
 assert len(q)==n
print('summary',dict(tot),'sourceTripleTerms',len(pool))
