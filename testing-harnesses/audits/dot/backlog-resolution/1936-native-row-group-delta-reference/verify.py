import pathlib,sys,json,collections,hashlib
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);out=d/"output";r=[]
for f in json.loads((d/"manifest.json").read_text()):
 n=f["name"];p0=d/(n+"-old.parquet");p1=d/(n+"-new.parquet");o=pq.ParquetFile(p0);v=pq.ParquetFile(p1)
 x=json.loads((out/(n+".json")).read_text());assert hashlib.sha256(p0.read_bytes()).hexdigest()==x["OldSHA"] and hashlib.sha256(p1.read_bytes()).hexdigest()==x["NewSHA"]
 for i,j in x["Matched"] or []:assert o.read_row_group(i).equals(v.read_row_group(j))
 pos=[k for at,nn in x["Deletes"] or [] for k in range(at,at+nn)];assert pos==sorted(set(pos))
 dest=out/(n+"-position-deletes.parquet");schema=pa.schema([pa.field("file_path",pa.string(),False,metadata={b"PARQUET:field_id":b"2147483546"}),pa.field("pos",pa.int64(),False,metadata={b"PARQUET:field_id":b"2147483545"})])
 uri="s3://table/data/"+x["OldSHA"]+".parquet"
 pq.write_table(pa.table({"file_path":[uri]*len(pos),"pos":pos},schema=schema),dest,compression="zstd")
 rec=pq.read_table(dest);assert rec["pos"].to_pylist()==pos and rec["file_path"].to_pylist()==[uri]*len(pos)
 proj=out/(n+"-new-groups.parquet");got=pq.read_table(proj)
 wants=pa.concat_tables([v.read_row_group(i) for i in x["Inserts"]]) if x["Inserts"] else v.read().slice(0,0)
 assert got.equals(wants)
 def row(t):return [(x["line"],x["size"]) for x in t.to_pylist()]
 s=set(pos);assert collections.Counter(z for i,z in enumerate(row(o.read())) if i not in s)+collections.Counter(row(got))==collections.Counter(row(v.read()))
 r.append(dict(case=n,exact=True,removed=len(pos),inserted=got.num_rows,projected=proj.stat().st_size,deletes=dest.stat().st_size,full=p1.stat().st_size,projected_sha256=hashlib.sha256(proj.read_bytes()).hexdigest(),deletes_sha256=hashlib.sha256(dest.read_bytes()).hexdigest()))
 print(r[-1])
(out/"verified.json").write_text(json.dumps(r,indent=2)+"\n")
