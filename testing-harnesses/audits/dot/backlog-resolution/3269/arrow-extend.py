import pathlib,sys,base64,struct,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1])
def extend_arrow(v,name):
 old=base64.b64decode(v,validate=True);base=8 if struct.unpack_from('<I',old)[0]==0xffffffff else 4;assert struct.unpack_from('<I',old,base-4)[0]==len(old)-base
 def u32(a):assert base<=a<=len(old)-4;return struct.unpack_from('<I',old,a)[0]
 def deref(a):d=u32(a);assert 0<d<len(old)-a;return a+d
 def table(t,maxfields):
  vt=t-struct.unpack_from('<i',old,t)[0];n,m=struct.unpack_from('<HH',old,vt);assert 4<=n<=4+2*maxfields and vt>=base and vt+n<=len(old) and t+m<=len(old)
  def field(i):
   if 4+2*i+2>n:return None
   d=struct.unpack_from('<H',old,vt+4+2*i)[0];return t+d if d else None
  return field
 def vec(t):
  n=u32(t);assert 4+4*n<=len(old)-t;return [deref(t+4+4*i)for i in range(n)]
 msg=deref(base);m=table(msg,5);assert old[m(1)]==1 and (m(3) is None or struct.unpack_from('<q',old,m(3))[0]==0)
 sc=deref(m(2));s=table(sc,4);fields=vec(deref(s(1)))
 # Prefix holds a new Message and Schema, plus a larger field vector.
 # Existing field graph and custom metadata/feature vectors are retained
 # as one relocated opaque FlatBuffer region; all internal relative offsets survive.
 b=bytearray(old[:base])+bytearray(4)
 def align(n):b.extend(b'\0'*((-(len(b)-base))%n))
 def newtab(offsets,size,alignment=4):
  align(2);vt=len(b);b.extend(struct.pack('<HH'+'H'*len(offsets),4+len(offsets)*2,size,*offsets));align(alignment);t=len(b);b.extend(b'\0'*size);struct.pack_into('<i',b,t,t-vt);return t
 def off(slot,target):assert target>slot;struct.pack_into('<I',b,slot,target-slot)
 mt=newtab([4 if m(0)!=None else 0,6,8,0,12 if m(4)!=None else 0],16)
 if m(0)!=None:struct.pack_into('<h',b,mt+4,struct.unpack_from('<h',old,m(0))[0])
 b[mt+6]=1
 st=newtab([4 if s(0)!=None else 0,8,12 if s(2)!=None else 0,16 if s(3)!=None else 0],20)
 if s(0)!=None:struct.pack_into('<h',b,st+4,struct.unpack_from('<h',old,s(0))[0])
 off(base,mt);off(mt+8,st)
 align(4);fv=len(b);b.extend(struct.pack('<I',len(fields)+1)+b'\0'*(4*(len(fields)+1)));off(st+8,fv)
 align(8);oldstart=len(b);b.extend(old[base:]);shift=oldstart-base
 for j,a in enumerate(fields):off(fv+4+4*j,a+shift)
 for field,slot in [(m(4),mt+12),(s(2),st+12),(s(3),st+16)]:
  if field!=None:off(slot,deref(field)+shift)
 # A single required INT64 Arrow field, no children or dictionary.
 ft=newtab([4,0,8,12,0,0,0],16);b[ft+8]=2;off(fv+4+4*len(fields),ft)
 align(4);ns=len(b);raw=name.encode();b.extend(struct.pack('<I',len(raw))+raw+b'\0');off(ft+4,ns)
 it=newtab([4,8],12);struct.pack_into('<i',b,it+4,64);b[it+8]=1;off(ft+12,it)
 b.extend(b'\0'*((-len(b))%8));struct.pack_into('<I',b,base-4,len(b)-base)
 return base64.b64encode(b)
# Independent PyArrow schema decode checks every prior field, including field metadata,
# and the new required int64 field. pandas value copy is updated by a separate
# string relocation (same structure as GeoParquet proof, but a different key).
s=pathlib.Path('studies/3263/arrow-geo.py').read_text();s=s[s.index('def rewrite'):s.index('out=[]')].replace("==b'geo'","==b'pandas'");exec(s)
out=[]
for mode in ['default','positive','negative']:
 p=root/(mode+'.parquet');f=pq.ParquetFile(p);m=f.metadata.metadata;v=m[b'ARROW:schema'];old=m[b'pandas'];schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v)));d=f.read().to_pandas()
 for sel in [[0,2,5],[3,1]]:
  inds=[j for i in sel for j in range(i*256,min((i+1)*256,len(d)))];expect=pa.Table.from_pandas(d.iloc[inds],preserve_index=True).schema;name=expect.names[-1];new=expect.metadata[b'pandas'];v2=extend_arrow(v,name);sp=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v2)))
  # PyArrow writes nullable int64 index fields even if actual values nonnull;
  # our Parquet materializer can use required field if Arrow metadata says so.
  assert sp.equals(schema.append(pa.field(name,pa.int64(),nullable=False)),check_metadata=True)
  v3=rewrite(v2,old,new);final=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(v3)))
  assert final.equals(schema.append(pa.field(name,pa.int64(),nullable=False)).with_metadata({**schema.metadata,b'pandas':new}),check_metadata=True)
  out.append(dict(mode=mode,selected=sel,new_field=name,original_bytes=len(base64.b64decode(v)),extended_bytes=len(base64.b64decode(v2)),final_bytes=len(base64.b64decode(v3)),sha=hashlib.sha256(base64.b64decode(v3)).hexdigest(),original_fields_exact=True))
print(json.dumps(out,indent=2))
