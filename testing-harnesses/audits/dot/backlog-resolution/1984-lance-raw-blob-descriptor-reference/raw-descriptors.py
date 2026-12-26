import pathlib,sys,struct,json,hashlib,lance
sys.path.insert(0,'/tmp/zs-resume/studies/1975')
from closure import wire,one,varint,manifest_path,section
d=pathlib.Path(__file__).parent
def msg(m,k):return wire(one(m,k))
def exact(m,fields):
 if set(m)!=set(fields):raise ValueError(('unexpected message shape',m.keys(),fields))
def packed(m,k):
 a=[]
 for b in m.get(k,[]):
  if isinstance(b,int):a.append(b);continue
  i=0
  while i<len(b):v,i=varint(b,i);a.append(v)
 return a
def check_flat(m,width):
 exact(m,[1]);v=msg(m,1);exact(v,[1]);assert one(v,1)==width
def parse_page(raw,page,a):
 enc=msg(page,4);exact(enc,[2]);direct=msg(enc,2);exact(direct,[1]);any=msg(direct,1);exact(any,[1,2]);assert one(any,1)==b'/lance.encodings21.PageLayout'
 lay=msg(any,2);exact(lay,[3]);z=msg(lay,3);br=one(z,1,0);bd=one(z,2,0);n=one(z,5,0)
 assert br==0 and bd in (0,1) and one(z,4)==32 and one(z,6,0)==n and one(page,3,0)==n
 assert packed(z,8)==([3] if bd else [1])
 val=msg(z,7);exact(val,[13]);packed_struct=msg(val,13);exact(packed_struct,[1]);fs=packed_struct[1];assert len(fs)==5
 for f,width in zip(fs[:4],[8,64,64,32]):
  m=wire(f);exact(m,[1,2]);assert one(m,2)==width;check_flat(msg(m,1),width)
 m=wire(fs[4]);exact(m,[1,3]);assert one(m,3)==32;v=msg(m,1);exact(v,[2]);v=msg(v,2);exact(v,[1]);check_flat(msg(v,1),32)
 offsets=packed(page,1);sizes=packed(page,2);assert len(offsets)==len(sizes)==2
 assert all(o<=a and l<=a-o for o,l in zip(offsets,sizes))
 b,ix=[raw[o:o+l]for o,l in zip(offsets,sizes)]
 assert n>0 and len(ix)%(n+1)==0;w=len(ix)//(n+1);assert w in (1,2,4,8)
 inds=[int.from_bytes(ix[i*w:(i+1)*w],'little')for i in range(n+1)];assert inds[0]==0 and inds[-1]==len(b)
 out=[]
 for i,j in zip(inds,inds[1:]):
  if i>j or j>len(b):raise ValueError('index monotonicity/bounds')
  x=b[i:j]
  if bd:
   assert x and x[0] in (0,1);control=x[0];x=x[1:]
   if control:assert not x;out.append(None);continue
  if len(x)<29:raise ValueError('value frame')
  size=struct.unpack_from('<I',x)[0];assert size==len(x)-4
  kind,pos,sz,blob_id,uri_len=struct.unpack_from('<BQQII',x,4)
  assert uri_len==len(x)-29 and kind<=5
  uri=x[29:].decode()
  out.append(dict(kind=kind,position=pos,size=sz,blob_id=blob_id,blob_uri=uri))
 return out
def read_file(file,col):
 b=file.read_bytes();a,c,g,ng,nc,maj,mi,magic=struct.unpack('<QQQIIHH4s',b[-40:]);assert (maj,mi,magic)==(2,2,b'LANC') and a<=c<=g and col<nc and c+16*nc<=g
 o,n=struct.unpack_from('<QQ',b,c+16*col);assert a<=o<=c and n<=c-o;raw=wire(b[o:o+n]);out=[]
 for pg in raw[2]:out+=parse_page(b,wire(pg),a)
 return out,len(raw[2])
results=[];seen=set()
for table in [pathlib.Path('/tmp/zs-resume/studies/1983/data/table'),d/'data/external-table',d/'data/multipage']:
 ds=lance.dataset(str(table))
 for v in ds.versions():
  ver=v['version'];cur=lance.dataset(str(table),version=ver)
  p=manifest_path(table,ver);b=p.read_bytes();o=struct.unpack('<Q',b[-16:-8])[0];m=section(b,o,len(b)-16);fid=next(one(wire(x),3,0) for x in m[1] if one(wire(x),2)==b'blob')
  for fr in cur.get_fragments():
   fs=[x for x in fr.data_files() if fid in x.fields];assert len(fs)==1;f=fs[0];col=f.column_indices[f.fields.index(fid)]
   key=(table.name,f.path,col)
   if key in seen:continue
   seen.add(key)
   exp=cur.scanner(columns=['blob'],fragments=[fr],with_row_id=True,include_deleted_rows=True,blob_handling='all_descriptions',with_row_address=True).to_table()['blob'].to_pylist()
   file=table/'data'/f.path;actual,pages=read_file(file,col)
   assert actual==exp,(table,ver,fr.fragment_id,actual,exp)
   kinds={}
   for x in actual:
    k='null' if x is None else str(x['kind']);kinds[k]=kinds.get(k,0)+1
   results.append(dict(case=table.name,version=ver,fragment=fr.fragment_id,path=f.path,column=col,rows=len(actual),pages=pages,kinds=kinds,source_sha=hashlib.sha256(file.read_bytes()).hexdigest()))
   print(table.name,ver,fr.fragment_id,len(actual),pages,kinds)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
print('distinct exact physical descriptor files',len(results))
