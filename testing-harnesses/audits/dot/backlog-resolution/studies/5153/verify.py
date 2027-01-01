import pathlib,sys,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.ipc as ipc
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);results=pathlib.Path(sys.argv[3])
for l in results.read_text().splitlines():
 r=json.loads(l);a=src/r['file'];b=out/r['file']
 with a.open('rb') as f:ap=f.read(r['prefix_bytes'])
 with b.open('rb') as f:bp=f.read(r['prefix_bytes'])
 assert ap==bp and hashlib.sha256(ap).hexdigest()==r['prefix_sha']
 A=pq.ParquetFile(a);B=pq.ParquetFile(b);assert A.num_row_groups==B.num_row_groups
 old=dict(A.metadata.metadata);new=dict(B.metadata.metadata)
 assert old[b'zeros3.commitment'].decode()==r['old_commit'] and int(old[b'zeros3.generation'])==r['old_gen']
 assert new[b'zeros3.commitment'].decode()==r['new_synthetic_commit'] and int(new[b'zeros3.generation'])==r['new_synthetic_gen']
 old.pop(b'zeros3.commitment');old.pop(b'zeros3.generation');new.pop(b'zeros3.commitment');new.pop(b'zeros3.generation');assert old==new
 n=0
 def wire(t):
  t=t.replace_schema_metadata(None);buf=pa.BufferOutputStream()
  with ipc.new_stream(buf,t.schema) as w:w.write_table(t)
  return buf.getvalue().to_pybytes()
 for j in range(A.num_row_groups):
  arow=A.read_row_group(j);brow=B.read_row_group(j);assert wire(arow)==wire(brow);n+=arow.num_rows
 print(json.dumps(dict(file=r['file'],rows=n,groups=A.num_row_groups,prefix=r['prefix_bytes'],old_footer=r['old_footer_bytes'],new_footer=r['new_footer_bytes'],all_values_exact=True,synthetic_receipt_only=True)),flush=True)
