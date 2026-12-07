import io,struct,sys,zipfile,pathlib,hashlib
import pyarrow as pa,pyarrow.parquet as pq
a,b=map(pathlib.Path,sys.argv[1:])
cols={f'f{i:03d}':[] for i in range(0,556,37)}
with zipfile.ZipFile(a) as z, z.open('UCI HAR Dataset/test/X_test.txt') as f:
 for l in f:
  v=l.split()
  assert len(v)==561
  for j,k in enumerate(cols):cols[k].append(float(v[37*j]))
assert len(cols)==16 and all(len(v)==2947 for v in cols.values())
r=b''.join(struct.pack(f'<{len(v)}d',*v) for v in cols.values())
(b/'har-holdout.f64').write_bytes(r)
t=pa.table({k:pa.array(v,type=pa.float64()) for k,v in cols.items()})
for c in ('none','snappy'):
 p=b/('har-holdout-'+c+'.parquet')
 pq.write_table(t,p,compression=c,use_dictionary=False,data_page_size=4096,write_batch_size=512,row_group_size=4096,data_page_version='2.0',write_statistics=True)
 got=pq.read_table(p)
 assert b''.join(struct.pack(f'<{len(got[k])}d',*got[k].to_pylist()) for k in cols)==r
 print(hashlib.sha256(p.read_bytes()).hexdigest(),p.name)
print(hashlib.sha256(r).hexdigest(),'har-holdout.f64')
