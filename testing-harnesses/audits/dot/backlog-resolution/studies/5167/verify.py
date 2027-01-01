import gzip,hashlib,json,pathlib,sys
import pyarrow.parquet as pq
out=pathlib.Path(sys.argv[1]);raw=gzip.open(sys.argv[2],'rb').read().splitlines()
events=[json.loads(z) for z in raw];assert len(events)==21559
rr=json.loads((out/'receipt.json').read_text());assert len(rr)==60
for r in rr:
 p=out/r['file'];b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==r['sha']
 off=len(b)-8-int.from_bytes(b[-8:-4],'little');assert off==r['prefix'] and hashlib.sha256(b[:off]).hexdigest()==r['prefix_sha']
 f=pq.ParquetFile(p);m=f.metadata.metadata
 assert m[b'zeros3.commitment'].decode()==r['commitment'] and int(m[b'zeros3.generation'])==r['generation'] and m[b'zeros3.schema_hash'].decode()==r['schema']
 fields=json.loads(m[b'zeros3.fields']);assert [z['id'] for z in fields]==[1,2,4]
 ids=[i for i in range(r['start'],min(r['end'],len(events))) if not (r['phase']>=3 and i==18)]
 new=len(events)+7
 if r['phase']>=3 and r['start']<=new<r['end']:ids.append(new)
 sizes=[];states=[];vals=[]
 for i in ids:
  v=1 if i==new else i
  if i==new:state=2;size=events[v]['v']
  elif r['phase']>=2 and 17<=i<37:state=2;size=events[v]['v']+1000+i-17
  elif i%31==0:state=1;size=None
  elif i%37==0:state=0;size=None
  else:state=2;size=events[v]['v']
  states.append(state);sizes.append(size);vals.append(raw[v])
 tab=f.read()
 assert len(ids)==r['count'] and tab['id'].to_pylist()==ids and tab['size'].to_pylist()==sizes and tab['source'].to_pylist()==vals
 assert tab[fields[0]['state']].to_pylist()==[2]*len(ids) and tab[fields[1]['state']].to_pylist()==states and tab[fields[2]['state']].to_pylist()==[2]*len(ids)
 print(json.dumps({'file':r['file'],'rows':len(ids),'source_generation':r['generation'],'source_commitment':r['commitment'],'parquet_bytes':len(b),'data_prefix':off,'exact':True}),flush=True)
