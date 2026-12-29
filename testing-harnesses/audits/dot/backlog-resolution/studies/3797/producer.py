import pathlib,sys,json,hashlib
import pyarrow as pa
import pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-v4-fields3797';out.mkdir(exist_ok=True)
source=base/'zs-v4-subset3754/manifest/root-2.parquet'
pin=json.load(open(pathlib.Path(__file__).parent.parent/'3754/out/producer.json'))
x=next(x for x in pin['physical']if x['location']=='manifest/root-2.parquet')
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
assert sha(source)==x['sha']
t=pq.read_table(source);rows=[]
for name,fieldid,rename in [('correct',6,'deleted_positions'),('wrong-id',606,'deleted_positions'),('wrong-name',6,'deleted_alias')]:
 fields=list(t.schema)
 i=t.schema.get_field_index('tracking');f=fields[i];subs=list(f.type);j=f.type.get_field_index('deleted_positions');old=subs[j]
 subs[j]=pa.field(rename,old.type,nullable=old.nullable,metadata={b'PARQUET:field_id':str(fieldid).encode()})
 fields[i]=pa.field(f.name,pa.struct(subs),nullable=f.nullable,metadata=f.metadata)
 schema=pa.schema(fields,metadata=t.schema.metadata)
 # Construct same actual values by positional nested array with replaced field
 # declaration, not synthetic blank rows.
 ca=t.column(i).combine_chunks();values=[ca.field(k)for k in range(len(subs))]
 arr=pa.StructArray.from_arrays(values,fields=subs,mask=ca.is_null())
 cols=[t.column(k)for k in range(t.num_columns)];cols[i]=arr
 o=pa.Table.from_arrays(cols,schema=schema)
 p=out/(name+'.parquet');pq.write_table(o,p,row_group_size=7,compression='snappy',use_dictionary=True,version='2.6',data_page_version='2.0')
 got=pq.read_table(p);assert got.equals(o) and got.column(i).combine_chunks().field(j).equals(ca.field(j))
 rows.append(dict(name=name,path=str(p),sha=sha(p),size=p.stat().st_size,rows=got.num_rows,field_id=fieldid,field_name=rename))
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
