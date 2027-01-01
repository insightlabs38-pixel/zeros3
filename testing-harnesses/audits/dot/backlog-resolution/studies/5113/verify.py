import pathlib,sys,json,hashlib,itertools
import pyarrow.parquet as pq
r=pathlib.Path(sys.argv[1]);ref=pathlib.Path(__file__).resolve().parents[1]/'5106'/'reference.py';namespace={'__file__':str(ref)};exec(compile(ref.read_text().split('\nimport itertools\n')[0],str(ref),'exec'),namespace)
N,make,val,norm=namespace['Node'],namespace['schema_node'],namespace['arrow_value'],namespace['normalize'];n=0
for p in sorted(r.glob('*.parquet')):
 a=pq.ParquetFile('/tmp/zs-nested5106/'+p.name);b=pq.ParquetFile(p);size=sum(a.metadata.row_group(i).total_byte_size for i in range(a.metadata.num_row_groups));expected=sum(a.metadata.row_group(i).num_rows for i in range(a.metadata.num_row_groups));assert b.metadata.num_rows==expected
 if size>16<<20:print(json.dumps(dict(name=p.name,source_rows=a.metadata.num_rows,projected_rows=b.metadata.num_rows,status='metadata_only_reference_budget')));continue
 at,bt=a.read(),b.read();at.validate(full=True);bt.validate(full=True);assert at.num_rows==bt.num_rows==expected and at.schema.names==bt.schema.names
 ids=itertools.count(1);root=N(0,'root','struct',tuple(make(x,ids) for x in at.schema));
 def rows(t):return [norm(root,{c.name:val(c,t.column(i)[j]) for i,c in enumerate(root.children)}) for j in range(t.num_rows)]
 assert rows(at)==rows(bt);print(json.dumps(dict(name=p.name,original_metadata_rows=a.metadata.num_rows,projected_rows=expected,values_exact=True,sha256=hashlib.sha256(p.read_bytes()).hexdigest())));n+=1
assert n>0 and (r/'repeated_no_annotation.parquet').exists()
