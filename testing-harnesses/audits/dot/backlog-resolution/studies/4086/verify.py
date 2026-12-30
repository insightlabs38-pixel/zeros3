import sys,pathlib,json,hashlib
import numpy as np,pyarrow as pa,pyarrow.parquet as pq,zarr
base=pathlib.Path(__file__).resolve().parent.parent
def verify(root):
 root=pathlib.Path(root);g=zarr.open_group(str(root),mode='r');t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);out=[]
 assert g.attrs['rows']==len(t)
 for c,name in enumerate(t.column_names,1):
  a=t.column(c-1).combine_chunks();valid=np.asarray(a.is_valid().to_pylist(),dtype=np.bool_);width=4 if pa.types.is_float32(a.type)else 8;raw=memoryview(a.buffers()[1]);values=b''.join(raw[(a.offset+i)*width:(a.offset+i+1)*width]for i,v in enumerate(valid)if v);mask=np.packbits(valid,bitorder='big').tobytes()
  q=g[f'c-{c}'];assert q.attrs['name']==name and q.attrs['rows']==len(t);v=q['values'][:];m=q['validity'][:];assert v.dtype==np.dtype('<f'+str(width)) and v.tobytes()==values and m.tobytes()==mask
  assert np.array_equal(np.unpackbits(m,bitorder='big')[:len(t)].astype(bool),valid)
  out.append({'column':c,'name':name,'rows':len(t),'nonNull':len(v),'width':width,'valuesSHA':hashlib.sha256(values).hexdigest(),'validitySHA':hashlib.sha256(mask).hexdigest()})
 return {'zarr':zarr.__version__,'numpy':np.__version__,'arrow':pa.__version__,'columns':out}
if __name__=='__main__':print(json.dumps(verify(sys.argv[1]),sort_keys=True,separators=(',',':')))
