import pathlib,gzip,json,collections,itertools,hashlib,time,sys
import pyarrow as pa
# Load the same exact reference functions without rerunning the fixture loop.
namespace={'__file__': str(pathlib.Path(__file__).with_name('reference.py'))}
source=pathlib.Path(__file__).with_name('reference.py').read_text().split('\nimport itertools\n')[0]
exec(compile(source,'reference.py','exec'),namespace)
Node=namespace['Node'];schema_node=namespace['schema_node'];check=namespace['check'];arrow_value=namespace['arrow_value']
R=pathlib.Path(__file__).resolve().parents[2];p=R/'fixtures/pypi4979/events.jsonl.gz';source_hash=hashlib.sha256(p.read_bytes()).hexdigest();assert source_hash=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
rows=collections.defaultdict(list);n=0
with gzip.open(p,'rt') as f:
 for line in f:
  v=json.loads(line);day=v['t']//86400000000;rows[v['project'],day].append(dict(id=v['id'],filename=v['filename'],size=v['v'],timestamp_us=v['t'],sha256=v['sha256']));n+=1
assert n==21559
# A derived nested grouping of all real events, not an original producer schema.
records=[]
for (project,day),events in sorted(rows.items()):
 for i in range(0,len(events),256):records.append(dict(project=project,day=day,part=i//256,events=events[i:i+256]))
schema=pa.schema([('project',pa.string()),('day',pa.int64()),('part',pa.uint32()),('events',pa.list_(pa.struct([('id',pa.string()),('filename',pa.string()),('size',pa.uint64()),('timestamp_us',pa.int64()),('sha256',pa.string())])))])
t=pa.Table.from_pylist(records,schema=schema);t.validate(full=True);assert sum(len(x['events']) for x in t.to_pylist())==n
ids=iter(range(1,1000000));root=Node(0,'root','struct',tuple(schema_node(f,ids) for f in schema));values=[{c.name:arrow_value(c,t.column(i)[j]) for i,c in enumerate(root.children)} for j in range(t.num_rows)]
assert values==records
start=time.perf_counter();r=check('actual_pypi_regrouped_nested',root,values);r.update(events=n,groups=len(rows),source_sha256=source_hash,reference_wall_s=time.perf_counter()-start,independent_arrow_values=True);print(json.dumps(r))
