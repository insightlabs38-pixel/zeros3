import hashlib,json,pathlib,sys
import pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]); out=pathlib.Path(sys.argv[2]); out.mkdir(exist_ok=True)
for r in json.loads(src.read_text()):
 p=pathlib.Path(r['path']); assert hashlib.file_digest(p.open('rb'),'sha256').hexdigest()==r['sha']; f=pq.ParquetFile(p)
 rows=[]
 for g in range(f.metadata.num_row_groups):
  rg=f.metadata.row_group(g);chunks=[]
  for c in range(rg.num_columns):
   v=rg.column(c);start=min(x for x in (v.dictionary_page_offset,v.data_page_offset) if x is not None and x>=0);size=v.total_compressed_size
   chunks.append(dict(RG=g,Col=c,Start=start,End=start+size,TotalComp=size))
  rows.append(dict(NumRows=rg.num_rows,Chunks=chunks))
 q=out/(p.stem+'.json');q.write_text(json.dumps(dict(Size=r['physical'],FooterOff=r['physical']-8-r['footer'],RowGroups=rows),separators=(',',':')))
 print(p.name, len(rows),sum(len(x['Chunks'])for x in rows),hashlib.file_digest(q.open('rb'),'sha256').hexdigest())
