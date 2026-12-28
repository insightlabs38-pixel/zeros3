import pathlib,sys,struct,json,copy,hashlib,base64,tempfile
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1])
s=pathlib.Path('studies/3250/bloom-project.py').read_text();s=s[:s.index('import ctypes,random')].replace("not in (b'pandas',b'geo')","not in (b'geo',)");exec(s)
def readfoot(b):
 n=struct.unpack_from('<I',b,len(b)-8)[0];at=len(b)-8-n;r=Reader(b,at);f=r.st();assert r.at==len(b)-8;return f,at
def addindex(projected,idxfile,metadata):
 b=projected.read_bytes();f,at=readfoot(b);x=idxfile.read_bytes();xf,xat=readfoot(x);out=bytearray(b[:at]);newrows=val(xf,4)[1];oldrows=val(f,4)[1];assert len(newrows)==len(oldrows)
 schema=val(f,2)[1];ixschema=val(xf,2)[1];assert len(ixschema)==2 and val(ixschema[0],5)==1;setv(schema[0],5,val(schema[0],5)+1);schema.append(ixschema[1])
 if 7 in f:
  assert 7 in xf and len(val(xf,7)[1])==1;val(f,7)[1].extend(val(xf,7)[1])
 added=0
 for g,ig in zip(oldrows,newrows):
  assert val(g,3)==val(ig,3)
  c=val(ig,1)[1][0];m=val(c,3);starts=[val(m,k)for k in (9,10,11)if k in m];off=min(starts);size=val(m,7);assert off>=4 and off+size<=xat
  delta=len(out)-off;out+=x[off:off+size];added+=size
  for k in (9,10,11):
   if k in m:setv(m,k,val(m,k)+delta)
  setv(c,2,0);assert not any(k in c for k in [4,5,6,7]) and not any(k in m for k in [14,15])
  val(g,1)[1].append(c);setv(g,2,val(g,2)+val(m,6))
  if 6 in g:setv(g,6,val(g,6)+size)
 for kv in val(f,5)[1]:
  k=val(kv,1)
  if k in metadata:setv(kv,2,metadata[k])
 raw=st(f);out+=raw+struct.pack('<I',len(raw))+b'PAR1';assert out[:at]==b[:at]
 return bytes(out),added,at
res=[]
with tempfile.TemporaryDirectory(prefix='zs-pandasindex3267-',dir='/tmp') as t:
 t=pathlib.Path(t)
 for mode in ['default','positive','negative']:
  p=root/(mode+'.parquet');f=pq.ParquetFile(p,page_checksum_verification=True);d=f.read().to_pandas();n=len(d)
  for sel in [[0,2,5],[3,1]]:
   q=t/'projected.parquet';project(p,sel,q)
   inds=[k for i in sel for k in range(i*256,min((i+1)*256,n))];expected=d.iloc[inds]
   full=pa.Table.from_pandas(expected,preserve_index=True);name=full.column_names[-1];assert name not in f.schema_arrow.names
   index=full.select([name]).replace_schema_metadata(None);ip=t/'index.parquet'
   with pq.ParquetWriter(ip,index.schema,compression='zstd',use_dictionary=False,write_page_checksum=True,write_page_index=False,store_schema=False) as w:
    at=0
    for gi in sel:
     count=f.metadata.row_group(gi).num_rows;w.write_table(index.slice(at,count));at+=count
   md={b'pandas':full.schema.metadata[b'pandas'],b'ARROW:schema':base64.b64encode(full.schema.serialize().to_pybytes())}
   observed,added,preserved=addindex(q,ip,md);dest=t/'out.parquet';dest.write_bytes(observed)
   g=pq.ParquetFile(dest,page_checksum_verification=True);actual=g.read().to_pandas();assert actual.equals(expected) and actual.index.name==expected.index.name
   assert g.schema_arrow.names==full.schema.names
   res.append(dict(mode=mode,selected=sel,rows=len(expected),expanded_index_name=name,output_bytes=len(observed),new_index_page_bytes=added,unchanged_original_prefix_bytes=preserved,sha=sha(observed),query_index_sha=hashlib.sha256(repr(list(actual.index)).encode()).hexdigest()))
print(json.dumps(res,indent=2))
