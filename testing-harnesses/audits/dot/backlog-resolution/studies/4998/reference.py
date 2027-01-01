"""Actual independent complex Matrix Market corpus: field/symmetry and shared-coordinate geometry."""
import collections,hashlib,io,json,pathlib,struct,sys
import numpy as np, scipy.io as sio, zstandard as zs
def sha(b):return hashlib.sha256(b).hexdigest()
def uv(n):
 assert n>=0
 out=bytearray()
 while n>=128:out.append(n&127|128);n>>=7
 out.append(n);return out
def hrows(shape,rows):
 h=hashlib.sha256(b'ZeroS3 complex coordinate reference v1\0'+struct.pack('<QQ',*shape))
 for v in rows:h.update(struct.pack('<QQQQ',*v))
 return h.hexdigest()
def read_native(raw):
 it=iter(raw.decode('ascii').splitlines())
 hdr=next(it).lower().split();assert hdr[:4]==['%%matrixmarket','matrix','coordinate','complex']
 symmetry=hdr[4];assert symmetry in ('general','symmetric','hermitian','skew-symmetric')
 records=(l.split() for l in it if l.strip() and not l.lstrip().startswith('%'))
 m,n,stored=map(int,next(records));rows=[]
 def bits(v):return struct.unpack('<Q',struct.pack('<d',float(v.replace('D','E').replace('d','e'))))[0]
 for a,b,x,y in records:
  i,j=int(a)-1,int(b)-1; rr,ii=bits(x),bits(y)
  assert 0<=i<m and 0<=j<n
  assert symmetry=='general' or i>=j
  assert symmetry!='hermitian' or i!=j or ii&((1<<63)-1)==0
  assert symmetry!='skew-symmetric' or i!=j
  rows.append((i,j,rr,ii))
 assert len(rows)==stored
 expanded=sorted(rows+[(j,i,rr^((1<<63) if symmetry=='skew-symmetric' else 0),ii^((1<<63) if symmetry in ('hermitian','skew-symmetric') else 0)) for i,j,rr,ii in rows if symmetry!='general' and i!=j])
 assert len({(i,j) for i,j,_,_ in expanded})==len(expanded)
 return (m,n),symmetry,sorted(rows),expanded
def arrayrows(a):
 a=a.tocoo();idx=np.lexsort((a.col,a.row));data=np.ascontiguousarray(a.data[idx],dtype='<c16').view('<u8').reshape(-1,2)
 return [(int(i),int(j),int(r),int(t)) for i,j,(r,t) in zip(a.row[idx],a.col[idx],data)]
compressor=zs.ZstdCompressor(level=3)
def frame(coords,data,w):
 raw=uv(len(coords))+coords+data
 shuffled=uv(len(coords))+coords+b''.join(data[i::w] for i in range(w))
 return len(raw),min(len(compressor.compress(raw)),len(compressor.compress(shuffled)))
for p in sorted(pathlib.Path(sys.argv[1]).glob('*.source.mtx')):
 raw=p.read_bytes(); shape,symmetry,stored,expected=read_native(raw)
 a=sio.mmread(io.BytesIO(raw));got=arrayrows(a)
 assert a.shape==shape and len(got)==len(expected)
 assert [x[:2] for x in got]==[x[:2] for x in expected]
 diff=sum(x!=y for x,y in zip(got,expected)); zeroonly=sum(x!=y and all(a==b or (a&((1<<63)-1)==b&((1<<63)-1)==0) for a,b in zip(x[2:],y[2:])) for x,y in zip(got,expected))
 # Preserve source text semantics separately from external reader's floating parser.
 # Roundtrip external parsed values through the actual writer at full precision.
 buf=io.BytesIO();sio.mmwrite(buf,a,precision=17,symmetry='general')
 replay=arrayrows(sio.mmread(io.BytesIO(buf.getvalue())))
 assert replay==got,(p,'external replay differs')
 print(json.dumps(dict(kind='identity',file=p.name,wireSHA=sha(raw),wire=len(raw),shape=shape,symmetry=symmetry,stored=len(stored),expanded=len(got),source_bits_sha=hrows(shape,expected),external_bits_sha=hrows(shape,got),parser_row_diff=diff,signed_zero_only=zeroonly,external_roundtrip=True,external_general_wire=len(buf.getvalue())),sort_keys=True),flush=True)
 for span in (8,64,512):
  for view,rr in [('stored',stored),('expanded',expected)]:
   groups=collections.defaultdict(list)
   for i,j,x,y in rr:groups[i//span].append((i,j,x,y))
   totals=collections.Counter();selected=collections.Counter();sample={((i*7919)%shape[0])//span for i in range(32)}
   for g,rows in groups.items():
    by=collections.defaultdict(list)
    for i,j,x,y in rows:by[i].append((j,x,y))
    coords=bytearray();re=bytearray();im=bytearray();inter=bytearray();prev=-1
    for i,values in by.items():
     coords+=uv(i%span+1 if prev<0 else i-prev)+uv(len(values));prev=i;last=-1
     for j,x,y in values:
      coords+=uv(j-last);last=j;xx=struct.pack('<Q',x);yy=struct.pack('<Q',y);re+=xx;im+=yy;inter+=xx+yy
    a,b=frame(coords,re,8),frame(coords,im,8)
    arms={'separate':(a[0]+b[0],a[1]+b[1]),'interleaved':frame(coords,inter,16),'planar':frame(coords,re+im,8)}
    for arm,(ra,wi) in arms.items():
     totals[arm+'_raw']+=ra;totals[arm+'_wire']+=wi
     if g in sample:selected[arm]+=wi
   print(json.dumps(dict(kind='geometry',file=p.name,view=view,span=span,groups=len(groups),entries=len(rr),charges=totals,selected=selected),sort_keys=True),flush=True)
