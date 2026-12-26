import pathlib,sys,json,hashlib
import pyarrow.parquet as pq,pyarrow as pa
d=pathlib.Path(sys.argv[1]);o=pathlib.Path(sys.argv[2]);rows=[]
for f in json.loads((d/"manifest.json").read_text()):
 n=f["name"];p=d/(n+".parquet");q=o/(n+".parquet")
 if f["missing"]:
  assert not q.exists();rows.append(dict(case=n,missing=True));continue
 old=pq.read_table(p);got=pq.read_table(q)
 cols={int(x.metadata[b"PARQUET:field_id"]):x.name for x in old.schema}
 assert got.column_names==["descriptive_text_for_today_β","ordinal_today"]
 for j,i in enumerate([1,2]):
  assert got.schema[j].metadata[b"PARQUET:field_id"]==str(i).encode() and got.schema[j].metadata[b"field-proof"]==f"identity-{i}".encode()
  assert got.column(j).equals(old.column(cols[i]))
 assert got.schema.metadata[b"campaign"]==b"field-id-reference"
 fm=pq.ParquetFile(q).metadata
 for g in range(fm.num_row_groups):
  r=fm.row_group(g);assert r.sorting_columns[0].column_index==1
  for c in range(r.num_columns):assert r.column(c).has_column_index and r.column(c).has_offset_index
 rows.append(dict(case=n,rows=got.num_rows,sha256=hashlib.sha256(q.read_bytes()).hexdigest(),bytes=q.stat().st_size,metadata_exact=True,sorting_exact=True,page_indexes=True))
 print(rows[-1])
(o/"verified.json").write_text(json.dumps(rows,indent=2)+"\n")
