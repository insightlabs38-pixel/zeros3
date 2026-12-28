import pathlib,sys,json,hashlib,pyarrow as pa
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);m=json.load(open('studies/3241/out/result.json'));raw=(src/'nested.arrows').read_bytes();assert hashlib.sha256(raw).hexdigest()==m['source_sha'];ms=m['messages'];eos=b'\xff'*4+b'\0'*4
# At third record, retain earlier parent dictionary (id0) while the
# nested child (id1) has a new full replacement. Source frame bodies
# are unchanged actual locally produced data; this is a controlled
# legal-state test, not claimed ordinary producer behavior.
rec=[i for i,x in enumerate(ms)if x['type']=='record batch'];lo=rec[1]+1;hi=rec[2]
drop=[i for i in range(lo,hi)if ms[i]['type']=='dictionary' and ms[i]['id']==0];assert len(drop)==1
frames=[];out=bytearray()
for i,m in enumerate(ms):
 if i in drop:continue
 z=dict(m);z['start']=len(out);out+=raw[m['start']:m['end']];z['end']=len(out);frames.append(z)
out+=eos
try:
 batches=list(pa.ipc.open_stream(bytes(out)));expected=[r for b in batches for r in b.to_pylist()];valid=True;err=None
except Exception as e:
 valid=False;err=str(e);batches=[]
result=dict(valid_control_source=valid,error=err,source_sha=hashlib.sha256(out).hexdigest())
if valid:
 (root/'retained-parent.arrows').write_bytes(out);rec=[j for j,x in enumerate(frames)if x['type']=='record batch'];first=rec[2];schema=bytes(out[:frames[0]['end']]);full=[];chains={}
 for j,m in enumerate(frames[:first]):
  if m['type']!='dictionary':continue
  full.append(j)
  if m['delta']:chains[m['id']].append(j)
  else:chains[m['id']]=[j]
 active=sorted(j for c in chains.values()for j in c)
 def test(ids):
  ids=ids+[first];x=schema+b''.join(out[frames[j]['start']:frames[j]['end']]for j in ids)+eos
  try:got=pa.ipc.open_stream(x).read_all().to_pylist();return dict(bytes=len(x),exact=got==batches[2].to_pylist(),error=None,sha=hashlib.sha256(x).hexdigest())
  except Exception as e:return dict(bytes=len(x),exact=False,error=str(e))
 result.update(conservative=test(full),naive_minimal=test(active),included_conservative=full,included_naive=active,frames=frames)
print(json.dumps(result,indent=2))
