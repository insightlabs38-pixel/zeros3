import pathlib,sys,struct,json,copy,hashlib,base64,tempfile,zlib
import numpy as np,pandas as pd,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1])
s=pathlib.Path('studies/3250/bloom-project.py').read_text();s=s[:s.index('import ctypes,random')].replace("not in (b'pandas',b'geo')","not in (b'geo',)");exec(s)
s=pathlib.Path('studies/3269/arrow-extend.py').read_text();exec(s[s.index('def extend_arrow'):s.index('# Independent PyArrow')])
s=pathlib.Path('studies/3263/arrow-geo.py').read_text();exec(s[s.index('def rewrite'):s.index('out=[]')].replace("==b'geo'","==b'pandas'"))
def readfoot(b):
 n=struct.unpack_from('<I',b,len(b)-8)[0];at=len(b)-8-n;r=Reader(b,at);f=r.st();assert r.at==len(b)-8;return f,at
def delta_payload(first,step,n,block=4096):
 assert n>0 and -2**63<=first+(n-1)*step<2**63 and -2**63<=first<2**63
 h=bytearray(uv(block)+uv(4)+uv(n)+uv(zz(first)));least=uv(zz(step))
 for _ in range((n-1+block-1)//block):h+=least+b'\0'*4
 return bytes(h)
def pages(first,step,n):
 data=bytearray();at=0;npages=0
 while at<n:
  k=min(1<<20,n-at);payload=delta_payload(first+at*step,step,k);crc=zlib.crc32(payload);crc=crc if crc<2**31 else crc-2**32
  ph={1:(5,0),2:(5,len(payload)),3:(5,len(payload)),4:(5,crc),5:(12,{1:(5,k),2:(5,5),3:(5,3),4:(5,3)})};data+=st(ph)+payload;at+=k;npages+=1
 return bytes(data),npages
def leaf(name):return {1:(5,2),3:(5,0),4:(8,name.encode())}
def column(name,n,off,size):
 md={1:(5,2),2:(9,(5,[5,3])),3:(9,(8,[name.encode()])),4:(5,0),5:(6,n),6:(6,size),7:(6,size),9:(6,off)}
 return {2:(6,0),3:(12,md)}
def addindex(projected,name,firsts,step,metadata):
 b=projected.read_bytes();f,at=readfoot(b);out=bytearray(b[:at]);groups=val(f,4)[1];schema=val(f,2)[1];setv(schema[0],5,val(schema[0],5)+1);schema.append(leaf(name))
 if 7 in f:val(f,7)[1].append({1:(12,{})})
 added=npages=0
 for g,first in zip(groups,firsts):
  n=val(g,3);p,k=pages(first,step,n);c=column(name,n,len(out),len(p));out+=p;added+=len(p);npages+=k
  val(g,1)[1].append(c);setv(g,2,val(g,2)+len(p))
  if 6 in g:setv(g,6,val(g,6)+len(p))
 for kv in val(f,5)[1]:
  k=val(kv,1)
  if k in metadata:setv(kv,2,metadata[k])
 raw=st(f);out+=raw+struct.pack('<I',len(raw))+b'PAR1';assert out[:at]==b[:at]
 return bytes(out),added,at,npages
res=[]
with tempfile.TemporaryDirectory(prefix='zs-pandasdelta3270-',dir='/tmp') as t:
 t=pathlib.Path(t)
 for mode in ['default','positive','negative']:
  p=root/(mode+'.parquet');f=pq.ParquetFile(p,page_checksum_verification=True);d=f.read().to_pandas();n=len(d);m=f.metadata.metadata;old=m[b'pandas'];desc=json.loads(old)['index_columns'][0]
  for sel in [[0,2,5],[3,1]]:
   q=t/'projected.parquet';project(p,sel,q)
   inds=[k for i in sel for k in range(i*256,min((i+1)*256,n))];expected=d.iloc[inds];full=pa.Table.from_pandas(expected,preserve_index=True);name=full.column_names[-1];new=full.schema.metadata[b'pandas']
   md={b'pandas':new,b'ARROW:schema':rewrite(extend_arrow(m[b'ARROW:schema'],name),old,new)}
   observed,added,preserved,npg=addindex(q,name,[desc['start']+i*256*desc['step']for i in sel],desc['step'],md)
   dest=t/'out.parquet';dest.write_bytes(observed);g=pq.ParquetFile(dest,page_checksum_verification=True);actual=g.read().to_pandas();assert actual.equals(expected) and actual.index.name==expected.index.name
   assert g.schema_arrow.field(name).nullable==False
   res.append(dict(mode=mode,selected=sel,rows=len(expected),name=name,output_bytes=len(observed),new_index_page_bytes=added,unchanged_original_prefix_bytes=preserved,pages=npg,sha=sha(observed)))
 # Large isolated required column generated directly, no other data rewritten.
 for step,first in [(3,-200),(-5,100000000)]:
  n=10000003;data,k=pages(first,step,n);name='row';f={1:(5,2),2:(9,(12,[{4:(8,b'schema'),5:(5,1)},leaf(name)])),3:(6,n),4:(9,(12,[{1:(9,(12,[column(name,n,4,len(data))])),2:(6,len(data)),3:(6,n),5:(6,4),6:(6,len(data))}])),7:(9,(12,[{1:(12,{})}]))};raw=st(f);b=b'PAR1'+data+raw+struct.pack('<I',len(raw))+b'PAR1';p=t/'large.parquet';p.write_bytes(b)
  x=pq.ParquetFile(p,page_checksum_verification=True).read().column(0).combine_chunks().to_numpy();assert len(x)==n and np.array_equal(x,first+np.arange(n,dtype=np.int64)*step)
  res.append(dict(mode='large',rows=n,first=first,step=step,output_bytes=len(b),new_index_page_bytes=len(data),pages=k,sha=sha(b),physical_value_bytes=8*n))
print(json.dumps(res,indent=2))
