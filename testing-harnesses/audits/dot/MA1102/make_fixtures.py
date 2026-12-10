from pathlib import Path
import pyarrow as pa
import pyarrow.parquet as pq
assert pa.__version__=='22.0.0'
p=Path(__file__).resolve().parent
source=p.parent/'ma863'/'data'/'wide_plain.parquet'
t=pq.read_table(source)
for j in range(12):
 q=t.replace_schema_metadata({b'zeroS3-audit-fixture-variant':f'cold-scan-{j:02}'.encode()})
 file=p/'cold'/f'wide-{j:02}.parquet'
 pq.write_table(q,file,row_group_size=128,use_dictionary=True,compression='SNAPPY',data_page_version='1.0')
 print(j,file.stat().st_size)
