import pathlib,sys,json,hashlib
import pyarrow as pa, pyarrow.parquet as pq,pyarrow.compute as pc
d=pathlib.Path(sys.argv[1]);o=d/"output";src=pq.read_table(d/"source.parquet");rows=[]
for n in ["required-text","optional-text","optional-null-text","required-int","optional-null-int"]:
 p=o/(n+".parquet");a=pq.read_table(p);assert a.num_rows==src.num_rows and a.column_names==["default_current","ordinal_today"]
 assert a["ordinal_today"].equals(src["old_ordinal"]) and int(a.schema[1].metadata[b"PARQUET:field_id"])==2
 isint="int" in n;null="null" in n;assert int(a.schema[0].metadata[b"PARQUET:field_id"])==(4 if isint else 1)
 assert a.schema[0].type==(pa.int64() if isint else pa.string())
 if null:assert a["default_current"].null_count==a.num_rows
 else:assert pc.all(pc.equal(a["default_current"],pa.scalar(42 if isint else "default-β",type=a.schema[0].type))).as_py()
 f=pq.ParquetFile(p)
 for i in range(f.metadata.num_row_groups):
  g=f.metadata.row_group(i)
  assert g.sorting_columns[0].column_index==1 and g.column(1).has_offset_index and g.column(1).has_column_index
 rows.append(dict(case=n,bytes=p.stat().st_size,rows=a.num_rows,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),exact=True))
 print(rows[-1])
(o/"verified.json").write_text(json.dumps(rows,indent=2)+"\n")
