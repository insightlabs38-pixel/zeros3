import pathlib,sys,json,hashlib,contextlib,io,importlib.util,os
import numpy as np,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('normalized4059',base/'4059/witness.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
spec=importlib.util.spec_from_file_location('verify4086',base/'4086/verify.py');v=importlib.util.module_from_spec(spec);spec.loader.exec_module(v)
def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(jar))
 orig=json.loads(buf.getvalue());assert orig==json.load(open(base/'4059/out/manifest.json'));t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);z=root/'analytics';z.mkdir()
 def write(p,obj):p.write_text(json.dumps(obj,sort_keys=True,separators=(',',':')))
 def rec(p):b=p.read_bytes();return {'path':str(p.relative_to(root)),'bytes':len(b),'sha':hashlib.sha256(b).hexdigest()}
 write(z/'.zgroup',{'zarr_format':2});write(z/'.zattrs',{'rows':len(t),'layout':'compact nonnull values + MSB packed validity'})
 for c,name in enumerate(t.column_names,1):
  a=t.column(c-1).combine_chunks();valid=np.asarray(a.is_valid().to_pylist(),dtype=np.bool_);width=4 if pa.types.is_float32(a.type)else 8;raw=memoryview(a.buffers()[1]);values=b''.join(raw[(a.offset+i)*width:(a.offset+i+1)*width]for i,q in enumerate(valid)if q);mask=np.packbits(valid,bitorder='big').tobytes();group=z/f'c-{c}';group.mkdir();write(group/'.zgroup',{'zarr_format':2});write(group/'.zattrs',{'name':name,'rows':len(t),'validity_encoding':'MSB packed, one bit per logical row'})
  for name,n,dtype,body in [('values',len(values)//width,'<f'+str(width),values),('validity',len(mask),'|u1',mask)]:
   d=group/name;d.mkdir();write(d/'.zarray',{'zarr_format':2,'shape':[n],'chunks':[max(1,n)],'dtype':dtype,'compressor':None,'fill_value':None,'order':'C','filters':None});write(d/'.zattrs',{})
   if name=='values':
    p=root/'norm'/'cols'/f'{c}.bin';assert p.read_bytes()==body;os.link(p,d/'0')
   else:(d/'0').write_bytes(body)
 verified=v.verify(z);analytic=[rec(p)for p in sorted(z.rglob('*'))if p.is_file()];maps=[p for p in orig['normalizedFiles']if p['path'].startswith('norm/maps/')]
 print(json.dumps({'sources':orig['sources'],'analyticFiles':analytic,'normalizedFiles':maps+analytic,'rawBytes':orig['rawBytes'],'normalizedBytes':sum(p['bytes']for p in maps+analytic),'verified':verified},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
