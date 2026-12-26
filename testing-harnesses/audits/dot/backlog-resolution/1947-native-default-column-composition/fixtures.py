import pathlib,sys,hashlib,json
import pyarrow as pa,pyarrow.parquet as pq
p=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True,parents=True)
t=pq.read_table(p);f=pa.schema([pa.field("default_current",pa.string(),False,metadata={b"PARQUET:field_id":b"99"}),pa.field("old_ordinal",pa.int64(),False,metadata={b"PARQUET:field_id":b"2"})])
tab=pa.Table.from_arrays([t.column(0),t.column(1)],schema=f)
q=d/"source.parquet";pq.write_table(tab,q,compression="zstd",row_group_size=512,write_page_index=True,sorting_columns=[pq.SortingColumn(1,False,False)])
assert pq.read_table(q).equals(tab,check_metadata=True)
(d/"source.json").write_text(json.dumps(dict(sha256=hashlib.sha256(q.read_bytes()).hexdigest(),bytes=q.stat().st_size,rows=tab.num_rows,upstream_sha256=hashlib.sha256(p.read_bytes()).hexdigest()),indent=2)+"\n")
