import pathlib,sys,struct,json,hashlib,copy,base64,tempfile
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);src=base/'zs-pq-pandas-rich3274'/'collision.parquet';b=src.read_bytes()
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('import ctypes,random')])
n=struct.unpack_from('<I',b,len(b)-8)[0];r=Reader(b,len(b)-8-n);ft=r.st();schema=val(ft,2)[1]
f=pq.ParquetFile(src,page_checksum_verification=True);arrow=f.schema_arrow;source=f.read().to_pandas();rg=val(ft,4)[1][0];cols=val(rg,1)[1];ci=next(i for i in range(len(cols))if f.metadata.row_group(0).column(i).path_in_schema=='region')
c=copy.deepcopy(cols[ci]);md=val(c,3);off=val(md,11);page=Reader(b,off);h=page.st();assert val(h,1)==2;end=page.at+val(h,3);data=b[off:end];assert val(val(h,7),1)==56
# A single empty rowgroup with a real nonempty source dictionary page, no data pages.
rd=copy.deepcopy(schema[0]);setv(rd,5,1);field=next(x for x in schema[1:] if val(x,4)==b'region');setv(ft,2,(12,[rd,field]));setv(ft,3,0)
for k in [12,13,14,15,16,17]:
 md.pop(k,None)
setv(md,5,0);setv(md,6,page.at-off+val(h,2));setv(md,7,len(data));setv(md,9,0);setv(md,11,4)
for k in [4,5,6,7]:c.pop(k,None)
setv(c,2,0);g={1:(9,(12,[c])),2:(6,val(md,6)),3:(6,0),5:(6,4),6:(6,len(data))};setv(ft,4,(12,[g]))
if 7 in ft:setv(ft,7,(12,[val(ft,7)[1][ci]]))
pandas=json.loads(f.metadata.metadata[b'pandas']);pandas['columns']=[x for x in pandas['columns']if x['field_name']=='region'];d=pandas['index_columns'][0];d['stop']=d['start'];raw=json.dumps(pandas,separators=(',',':')).encode()
sch=pa.schema([arrow.field('region')],metadata={b'pandas':raw})
for kv in val(ft,5)[1]:
 k=val(kv,1)
 if k==b'pandas':setv(kv,2,raw)
 if k==b'ARROW:schema':setv(kv,2,base64.b64encode(sch.serialize().to_pybytes()))
rawft=st(ft);out=b'PAR1'+data+rawft+struct.pack('<I',len(rawft))+b'PAR1'
with tempfile.TemporaryDirectory()as tmp:
 p=pathlib.Path(tmp)/'empty-dictionary.parquet';p.write_bytes(out);g=pq.ParquetFile(p,page_checksum_verification=True)
 result=dict(source_categories=len(source['region'].cat.categories),dictionary_page_bytes=len(data),dictionary_values=val(val(h,7),1),file_bytes=len(out),sha=sha(out))
 for mode,t in [('whole',g.read()),('rowgroup',g.read_row_group(0))]:
  a=t['region'];d=t.to_pandas();result[mode]={'rows':len(d),'pandas_categories':len(d['region'].cat.categories),'arrow_chunks':a.num_chunks,'dictionary_sizes':[len(x.dictionary)for x in a.chunks]}
 print(json.dumps(result,indent=2))
