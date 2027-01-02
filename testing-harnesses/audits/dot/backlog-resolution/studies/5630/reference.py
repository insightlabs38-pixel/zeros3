from pathlib import Path
import sys,time
# Reuse exact prior source definitions, no rerunning prior experiment main.
base=Path(__file__).resolve().parents[1]/'5629'/'reference.py'
ns={'__file__':str(base),'__name__':'reference5629'}
exec(base.read_text(),ns)
ox=ns['ox'];atom=ns['atom'];unatom=ns['unatom'];old=ns['transform'];digest=ns['digest'];rename=ns['rename'];datasets=ns['datasets'];oxparse=ns['oxparse']
R=ns['R'];K,S,P,O=ns['K'],ns['S'],ns['PR'],ns['O'];kind=ns['kinds']['triple']
META=ox.NamedNode(R+'structure-graph')
def transform(q,seed):
 rows=list(q);ns['random'].Random(seed).shuffle(rows);nodes={};out=[];seq=0
 def fresh():
  nonlocal seq;seq+=1;return ox.BlankNode('x'+str(seed)+'_'+str(seq))
 def t(x):
  if x is None:return ox.DefaultGraph()
  if x[0] in ('I','L'):return atom(x)
  if x in nodes:return nodes[x]
  v=fresh();nodes[x]=v
  if x[0]=='B':return v
  if x[0]!='T':raise ValueError('term')
  out.append(ox.Quad(v,K,kind,META))
  for p,a in zip((S,P,O),x[1:]):out.append(ox.Quad(v,p,t(a),META))
  return v
 for a,b,c,d in rows:
  out.append(ox.Quad(t(a),t(b),t(c),t(d)))
 return ox.Dataset(out)
def decode(ds):
 structure={};asserted=[]
 for q in ds:
  if q.graph_name==META:
   if not isinstance(q.subject,ox.BlankNode) or q.predicate not in (K,S,P,O):raise ValueError('internal role')
   row=structure.setdefault(q.subject,{})
   if q.predicate in row:raise ValueError('duplicate role')
   row[q.predicate]=q.object
  else:asserted.append(q)
 memo={};used=set()
 def t(v,stack=()):
  if isinstance(v,ox.DefaultGraph):return None
  if isinstance(v,ox.NamedNode):return unatom(v)
  if not isinstance(v,ox.BlankNode):raise ValueError('encoded term')
  if v not in structure:return ('B',v.value)
  if v in stack or len(stack)>128:raise ValueError('cycle')
  if v in memo:return memo[v]
  row=structure[v]
  if set(row)!={K,S,P,O} or row[K]!=kind:raise ValueError('triple shape')
  a,b,c=(t(row[p],stack+(v,)) for p in (S,P,O))
  if a is None or a[0] not in ('I','B') or b is None or b[0]!='I' or c is None:raise ValueError('triple term kinds')
  val=('T',a,b,c);memo[v]=val;used.add(v);return val
 out=set()
 for q in asserted:
  a,b,c,d=(t(z) for z in (q.subject,q.predicate,q.object,q.graph_name))
  if a is None or a[0] not in ('I','B') or b is None or b[0]!='I' or c is None or d is not None and d[0] not in ('I','B'):raise ValueError('assertion types')
  out.add((a,b,c,d))
 if used!=set(structure):raise ValueError('unreachable structure')
 return out
def main():
 count=variants=noniso=0;units=[];oldQuads=newQuads=0
 for sub in ['rdf-n-triples/syntax','rdf-n-quads/syntax','rdf-n-triples/c14n']:
  for name,typ,result,d in datasets(sub):
   if 'Negative' in typ:continue
   try:q=oxparse((d/name).read_bytes(),name.endswith('.nq'))
   except Exception:continue
   if not any(x is not None and x[0] in ('T','B') for row in q for x in row):continue
   count+=1;ds=transform(q,1);oldq=old(q,1);oh=digest(oldq);h=digest(ds)
   restored=decode(ds);assert len(restored)==len(q) and digest(transform(restored,2))==h
   # Independent full role transform isomorphism digest must agree for original vs restored.
   assert digest(old(restored,3))==oh
   for i in range(8):assert digest(transform(rename(q,i+123),i+10))==h;variants+=1
   v=(('I','urn:comparison:new-s'),('I','urn:comparison:new-p'),('I','urn:comparison:new-o'),None);assert v not in q and digest(transform(q|{v},9))!=h;noniso+=1
   for row in q:
    if row[2][0]=='T':units.append(row[2])
   oldQuads+=len(oldq);newQuads+=len(ds)
   print(name,'assertions',len(q),'oldRoleQuads',len(oldq),'newQuads',len(ds),'exact=yes')
 for n in (16,128,1024):
  q={(('I',f'urn:explicit:reifier:{i}'),('I','urn:explicit:reifies'),units[i%len(units)],None) for i in range(n)}
  a=old(q,1);b=transform(q,2);st=time.monotonic();oh=digest(a);dt1=time.monotonic()-st;st=time.monotonic();h=digest(b);dt2=time.monotonic()-st
  assert digest(old(decode(b),3))==oh and digest(transform(rename(q,77),4))==h
  print('generatedReuse',n,'oldRoleQuads',len(a),'newQuads',len(b),'oldS',dt1,'newS',dt2,'exact=yes')
 print('summary',count,'renamedVariants',variants,'nonIso',noniso,'oldRoleQuads',oldQuads,'newQuads',newQuads)
if __name__=='__main__': main()
