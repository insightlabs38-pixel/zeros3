import pathlib,sys,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.compute as pc
d=pathlib.Path(sys.argv[1]);rows=[]
for r in json.loads((d/"receipt.json").read_text()):
 n=r["Name"];p=d/(n+".parquet");f=pq.ParquetFile(p);t=f.read()
 assert t.num_rows==r["Rows"] and t.column_names==["default_current"]
 fld=t.schema[0];isint="int" in n;null="null" in n
 assert fld.type==(pa.int64() if isint else pa.string()) and int(fld.metadata[b"PARQUET:field_id"])==(4 if isint else 1)
 assert fld.nullable==("optional" in n or "controlled" in n)
 col=t.column(0)
 if null:assert col.null_count==t.num_rows
 else:
  assert col.null_count==0
  eq=pc.equal(col,pa.scalar(42 if isint else "default-β",type=fld.type));assert pc.all(eq).as_py()
 for g in range(f.metadata.num_row_groups):
  c=f.metadata.row_group(g).column(0);s=c.statistics;assert s.null_count==(c.num_values if null else 0)
  if not null:assert s.min==s.max==(42 if isint else "default-β")
 # Actual separate Arrow producer comparison, same row group geometry and
 # dictionaries, for the 4k cases and controlled million.
 q=d/(n+"-arrow.parquet")
 with pq.ParquetWriter(q,t.schema,compression="NONE",use_dictionary=True) as w:
  at=0
  for j in range(f.metadata.num_row_groups):
   nr=f.metadata.row_group(j).num_rows;w.write_table(t.slice(at,nr));at+=nr
 assert pq.read_table(q).equals(t)
 rows.append(dict(name=n,rows=t.num_rows,groups=f.metadata.num_row_groups,native_bytes=p.stat().st_size,arrow_bytes=q.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),exact=True))
 print(rows[-1])
(d/"verified.json").write_text(json.dumps(rows,indent=2)+"\n")
