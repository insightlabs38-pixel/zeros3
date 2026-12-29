import pathlib,json,hashlib,struct
import pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
t=pq.read_table(base/'3947/out/observations-derived.parquet')
r=json.load(open(base/'3996/out/result.json'));files=[]
for f in r['files']:
 h=hashlib.sha256();row=0;groups=0;values=0
 for j,st in enumerate(f['stripes']):
  nr=st['rows']
  for c in range(len(t.column_names)):
   a=t.column(c).slice(row,nr).combine_chunks();width=4 if pa.types.is_float32(a.type) else 8
   raw=memoryview(a.buffers()[1]);valid=a.is_valid().to_pylist()
   for g,start in enumerate(range(0,nr,4096)):
    end=min(start+4096,nr);h.update(struct.pack('<QQQQQ',j,c+1,g,start,end-start))
    for i in range(start,end):
     h.update(bytes([int(valid[i])]))
     if valid[i]:h.update(raw[(a.offset+i)*width:(a.offset+i+1)*width]);values+=1
    groups+=1
  row+=nr
 files.append({'file':f"{f['stripeTarget']}-{f['codec']}.orc",'sha':h.hexdigest(),'groups':groups,'nonNull':values})
print(json.dumps({'files':files},sort_keys=True,separators=(',',':')))
