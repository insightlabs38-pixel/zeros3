from pathlib import Path
import pyarrow as pa,pyarrow.parquet as pq,sys
o=Path(sys.argv[1]);o.mkdir(parents=True,exist_ok=True)
fields=[pa.field('i',pa.int32(),False,metadata={b'PARQUET:field_id':b'1'}),pa.field('payload',pa.string(),metadata={b'PARQUET:field_id':b'2'})]
hidden=[pa.field('_row_id',pa.int64(),metadata={b'PARQUET:field_id':b'2147483540'}),pa.field('_last_updated_sequence_number',pa.int64(),metadata={b'PARQUET:field_id':b'2147483539'})]
def write(name,records,with_hidden):
 s=pa.schema(fields+(hidden if with_hidden else []));pq.write_table(pa.Table.from_pylist(records,schema=s),o/name,compression=None,row_group_size=2)
write('initial.parquet',[dict(i=i,payload='old-'+str(i)) for i in (10,20,30,40)],False)
write('updated.parquet',[dict(i=10,payload='old-10',_row_id=0,_last_updated_sequence_number=1),dict(i=30,payload='modified-30',_row_id=2,_last_updated_sequence_number=None),dict(i=40,payload='old-40',_row_id=3,_last_updated_sequence_number=1),dict(i=50,payload='new-50',_row_id=None,_last_updated_sequence_number=None)],True)
write('reordered.parquet',[dict(i=50,payload='new-50',_row_id=7,_last_updated_sequence_number=2),dict(i=40,payload='old-40',_row_id=3,_last_updated_sequence_number=1),dict(i=30,payload='modified-30',_row_id=2,_last_updated_sequence_number=2),dict(i=10,payload='old-10',_row_id=0,_last_updated_sequence_number=1)],True)
