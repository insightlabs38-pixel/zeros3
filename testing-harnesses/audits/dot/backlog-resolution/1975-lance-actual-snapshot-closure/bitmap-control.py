import lance,pyarrow as pa,pathlib,json
from digest import digest
p=pathlib.Path(__file__).parent;root=p/'data/bitmap-control'
n=50000
ds=lance.write_dataset(pa.table({'id':pa.array(range(n),type=pa.int64()),'size':pa.array([i%257 for i in range(n)],type=pa.int32())}),root,max_rows_per_file=n,data_storage_version='2.2')
ds.delete('id % 7 != 0')
f=ds.get_fragments()[0];print(ds.version,f.physical_rows,f.count_rows(),f.metadata.deletion_file)
print([(str(x.relative_to(root)),x.stat().st_size)for x in root.rglob('*')if x.is_file()])
