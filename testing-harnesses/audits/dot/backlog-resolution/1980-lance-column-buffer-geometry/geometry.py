import pathlib,json,struct,hashlib,sys
sys.path.insert(0,'/tmp/zs-resume/studies/1975')
from closure import wire,one,varint
d=pathlib.Path(__file__).parent/'data';rows=json.loads((d/'manifest.json').read_text())
def packed(m,k):
 out=[]
 for v in m.get(k,[]):
  if isinstance(v,int):out.append(v)
  else:
   i=0
   while i<len(v):x,i=varint(v,i);out.append(x)
 return out
def pairs(m,o,s):
 a,b=packed(m,o),packed(m,s)
 if len(a)!=len(b):raise ValueError('buffer pair length')
 return [[x,y] for x,y in zip(a,b)]
for r in rows:
 p=d/(r['name']+'.lance');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==r['sha256']
 a,c,g,ng,nc,maj,minor,magic=struct.unpack('<QQQIIHH4s',b[-40:])
 assert magic==b'LANC' and (maj,minor) in ((2,2),(0,3)) and a<=c<=g<=len(b)-40 and c+16*nc<=g and g+16*ng<=len(b)-40
 def table(o,n):
  return [[x,y] for x,y in struct.iter_unpack('<QQ',b[o:o+16*n])]
 gs=table(g,ng);cs=table(c,nc);cols=[];ranges=[]
 for off,n in cs:
  assert a<=off<=c and n<=c-off
  m=wire(b[off:off+n]);cb=pairs(m,3,4);ps=[]
  for p in m.get(2,[]):
   x=wire(p);pb=pairs(x,1,2);ps.append(pb)
   ranges.extend(pb)
  cols.append(dict(column_buffers=cb,pages=ps));ranges.extend(cb)
 assert gs==r['metadata']['global_buffers'] and cols==r['metadata']['columns'],r['name']
 ranges.extend(gs)
 actual=sorted(set((o,n)for o,n in ranges if n))
 assert all(o>=0 and n>=0 and o+n<=a for o,n in actual)
 # This producer's data/global buffers are disjoint (zero-length excluded). Preserve every gap/metadata byte.
 assert all(o+n<=q for (o,n),(q,m) in zip(actual,actual[1:]))
 r['physical']=dict(ranges=actual,meta_start=a,cmo=c,gbo=g,columns=cols,global_buffers=gs)
 print(r['name'],len(actual),a,len(b)-a)
(d.parent/'geometry.json').write_text(json.dumps(rows,indent=2)+'\n')
