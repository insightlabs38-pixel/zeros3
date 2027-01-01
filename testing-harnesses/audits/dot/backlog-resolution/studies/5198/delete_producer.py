from pathlib import Path
import pyarrow as pa,pyarrow.parquet as pq,sys
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
source='memory://warehouse/proof/legacy_delete_upgrade/data/00000-0-153001a8-dc43-4e8b-ad61-b691a1754e16-0-00001.parquet'
ps=pa.schema([pa.field('file_path',pa.string(),nullable=False,metadata={b'PARQUET:field_id':b'2147483546'}),pa.field('pos',pa.int64(),nullable=False,metadata={b'PARQUET:field_id':b'2147483545'})]);es=pa.schema([pa.field('i',pa.int32(),nullable=False,metadata={b'PARQUET:field_id':b'1'})]);pq.write_table(pa.Table.from_pylist([{'file_path':source,'pos':0}],schema=ps),out/'position.parquet');pq.write_table(pa.Table.from_pylist([{'i':2}],schema=es),out/'equality.parquet')
for n,s in [('position.parquet',ps),('equality.parquet',es)]:
 t=pq.ParquetFile(out/n).read();assert t.schema==s and t.num_rows==1
