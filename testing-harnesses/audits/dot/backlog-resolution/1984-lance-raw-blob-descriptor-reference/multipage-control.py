import lance,pyarrow as pa,pathlib
from lance import blob_field,blob_array
p=pathlib.Path(__file__).parent/'data';src=next(pathlib.Path('/tmp/zs-resume/studies/1980/data').glob('actual-near-old-2.2-16384-rev0.lance')).read_bytes()
n=1000;values=[None if i%19==0 else b'' if i%11==0 else src[i:i+(i%97+1)] for i in range(n)]
schema=pa.schema([pa.field('id',pa.int64()),blob_field('blob',inline_size_threshold=128,dedicated_size_threshold=2048)])
t=pa.table({'id':list(range(n)),'blob':blob_array(values)},schema=schema)
ds=lance.write_dataset(t,p/'multipage',data_storage_version='2.2',max_rows_per_file=n,max_page_bytes=2048)
assert ds.count_rows()==n
