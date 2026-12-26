import json,pathlib,sys,hashlib
import pyarrow.parquet as pq
p=pathlib.Path(sys.argv[1]);q=pq.ParquetFile(p);x=[q.metadata.row_group(i).num_rows for i in range(q.num_row_groups)]
pathlib.Path(sys.argv[2]).write_text(json.dumps(dict(source_sha256=hashlib.sha256(p.read_bytes()).hexdigest(),groups=x,rows=sum(x)),indent=2)+"\n")
print(x)
