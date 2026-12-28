import pathlib,sys,csv,hashlib,json,pyarrow as pa,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'
rows=list(csv.DictReader(src.open()));table=pa.table({'id':pa.array(range(len(rows)),type=pa.int64()),'latitude':pa.array([float(x['latitude'])if i%37 else None for i,x in enumerate(rows)],type=pa.float64()),'longitude':pa.array([float(x['longitude'])for x in rows],type=pa.float64()),'state':pa.array([x['state']for x in rows]),'city':pa.array([x['city']if i%17 else None for i,x in enumerate(rows)]),'coords':pa.array([[float(x['latitude']),float(x['longitude'])]if i%23 else None for i,x in enumerate(rows)],type=pa.list_(pa.float64()))})
out=[]
for codec in ['zstd','gzip']:
 p=root/f'airport-{codec}.parquet';pq.write_table(table,p,row_group_size=256,data_page_size=512,write_batch_size=64,use_dictionary=True,compression=codec,data_page_version='2.0',write_page_index=True,write_page_checksum=True)
 f=pq.ParquetFile(p,page_checksum_verification=True);assert f.read().equals(table);idx=sum(f.metadata.row_group(i).column(j).has_column_index for i in range(f.metadata.num_row_groups)for j in range(f.metadata.num_columns));off=sum(f.metadata.row_group(i).column(j).has_offset_index for i in range(f.metadata.num_row_groups)for j in range(f.metadata.num_columns))
 out.append(dict(file=p.name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,rows=table.num_rows,groups=f.metadata.num_row_groups,columns=f.metadata.num_columns,column_indexes=idx,offset_indexes=off,codec=codec))
print(json.dumps(out,indent=2))
