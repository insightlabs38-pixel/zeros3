import ctypes as C,pathlib,sys,json,hashlib,struct,re,random,collections
# Import guarded physical reference definitions without executing CLI inventory.
ref=pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0];exec(ref)
lib.ffgtbb.argtypes=[P,L,L,L,P,C.POINTER(I)]
lib.ffgdesll.argtypes=[P,I,L,C.POINTER(L),C.POINTER(L),C.POINTER(I)]
base=pathlib.Path(sys.argv[1]);extra=pathlib.Path(sys.argv[2]);rng=random.Random(4180)
mf=json.loads(pathlib.Path('studies/4178/out/result.json').read_text())
files=[(base/q['name'],q['physical']) for q in mf['sources'] if q['physical']]
for p in extra.glob('*.fits'):files.append((p,parse(p.read_bytes())))
sizes={'L':1,'B':1,'A':1,'I':2,'J':4,'K':8,'E':4,'D':8,'C':8,'M':16,'X':0}
def width(code,n):return (n+7)//8 if code=='X' else sizes[code]*n
def schema(b,h):
 cards={}
 for off in range(h['head'],h['data'],80):
  q=b[off:off+80];k=q[:8].decode().strip()
  if k=='END':break
  if q[8:10]!=b'= ':continue
  v=q[10:].decode().strip()
  if k=='TFIELDS' or k.startswith('TFORM'):
   v=v.split("'",2)[1].strip() if v.startswith("'") else v.split('/',1)[0].strip()
   if k in cards and cards[k]!=v:raise ValueError('duplicate schema')
   cards[k]=v
 n=int(cards['TFIELDS']);assert 0<=n<=999;cols=[];off=0
 for i in range(1,n+1):
  v=cards['TFORM'+str(i)]
  m=re.fullmatch(r'(\d*)([LXBIJKAEDCMPQ])([LXBIJKAEDCM]?)(?:\((\d+)\))?',v)
  if not m:raise ValueError(v)
  cnt=int(m[1] or 1);code=m[2];base=m[3];maximum=int(m[4]) if m[4] else -1
  if code in 'PQ':
   assert cnt in (0,1) and base in sizes
   nbytes=cnt*(8 if code=='P' else 16)
  else:
   assert not base and maximum==-1
   nbytes=width(code,cnt)
  cols.append(dict(index=i-1,offset=off,size=nbytes,repeat=cnt,code=code,element=base,maximum=maximum,form=v));off+=nbytes
 assert off==h['rowBytes'],(off,h['rowBytes'])
 return cols
results=[];cstat=collections.Counter()
for p,hs in files:
 b=p.read_bytes();st=I();f=P();lib.ffopen(C.byref(f),str(p).encode(),0,C.byref(st));assert st.value==0,(p,st.value)
 try:
  for i,h in enumerate(hs):
   if h['kind']!='BINTABLE':continue
   typ=I();st=I();lib.ffmahd(f,i+1,C.byref(typ),C.byref(st));assert st.value==0,(p,i,st.value)
   cols=schema(b,h)
   n=h['tableRows'];sel=[];desc=[]
   rows=sorted(set([0,max(0,n-1)]+[rng.randrange(n) for _ in range(12)])) if n else []
   for r in rows:
    for c in cols:
     start=h['data']+r*h['rowBytes']+c['offset'];size=c['size'];raw=b[start:start+size];assert len(raw)==size
     if size:
      a=C.create_string_buffer(size);st=I();lib.ffgtbb(f,r+1,c['offset']+1,size,C.cast(a,P),C.byref(st))
      if st.value==0:assert a.raw==raw,(p,i,r,c);cstat['fixedExact']+=1
      else:cstat['fixedUnavailable']+=1
     sel.append(dict(row=r,col=c['index'],sha=sha(raw),size=size))
   for c in cols:
    if c['code'] not in 'PQ' or c['repeat']==0:continue
    for r in range(n):
     start=h['data']+r*h['rowBytes']+c['offset']
     cnt,off=struct.unpack_from('>ii' if c['code']=='P' else '>qq',b,start);assert cnt>=0
     size=width(c['element'],cnt)
     if cnt:
      assert off>=0 and off+size<=h['heapBytes'],(p,i,c,r,cnt,off,size,h['heapBytes'])
      if c['maximum']>=0:assert cnt<=c['maximum'],(p,c,cnt)
     else:cstat['empty']+=1
     k=L();o=L();st=I();lib.ffgdesll(f,c['index']+1,r+1,C.byref(k),C.byref(o),C.byref(st))
     if st.value==0:assert k.value==cnt and o.value==off,(p,i,r,c,k.value,o.value,cnt,off);cstat['descriptorExact']+=1
     else:cstat['descriptorUnavailable']+=1
     raw=b[h['data']+h['heapOffset']+off:h['data']+h['heapOffset']+off+size] if cnt else b''
     desc.append(dict(row=r,col=c['index'],count=cnt,offset=off,size=size,sha=sha(raw)))
   results.append(dict(file=p.name,sourceSHA=sha(b),sourceSize=len(b),hdu=i,columns=cols,fixed=sel,descriptors=desc,zimage=h['zimage']))
 finally:st=I();lib.ffclos(f,C.byref(st))
# Cross-check actual Q producer vs original P arrays, not just descriptors.
q=next(x for x in results if x['file']=='q-derived.fits');v=next(x for x in results if x['file']=='theap-gap.fits')
assert [(a['count'],a['sha']) for a in q['descriptors']]==[(a['count'],a['sha']) for a in v['descriptors']]
print(json.dumps(dict(cfitsioVersion=float(version.value),stats=dict(cstat),tables=results),separators=(',',':')))
