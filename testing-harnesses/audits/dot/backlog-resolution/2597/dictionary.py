import pathlib,json,hashlib,struct,blosc2,pyarrow as pa
p=pathlib.Path(__file__).parent;source=next(x for x in json.loads((p.parent/'2596/fixtures.json').read_text())if x['name']=='go-dictionary')
a=blosc2.open(source['path'],mode='r',deserialize='safe');schema=a.schunk.meta['batcharray']['arrow_schema'];eos=b'\xff'*4+b'\0'*4
def field(b,t,i):
 vt=t-struct.unpack_from('<i',b,t)[0];size=struct.unpack_from('<H',b,vt)[0];slot=vt+4+2*i
 if slot+2>vt+size:return None
 n=struct.unpack_from('<H',b,slot)[0];return t+n if n else None
def indirect(b,at):return at+struct.unpack_from('<I',b,at)[0]
pieces=[];expected=[];ids=set();deltas=0;dicts=0
for q in source['selected']:
 b=a.schunk.get_vlblock(q['chunk'],q['block']);assert b.startswith(schema)and b.endswith(eos);pieces.append(b[len(schema):-8]);expected.extend(pa.ipc.open_stream(pa.py_buffer(b)).read_all().to_pylist())
 for m in pa.ipc.MessageReader.open_stream(pa.py_buffer(b)):
  if str(m.type)!='dictionary':continue
  d=m.metadata.to_pybytes();root=struct.unpack_from('<I',d,0)[0];table=indirect(d,field(d,root,2));idat=field(d,table,0);delta=field(d,table,2)
  ids.add(struct.unpack_from('<q',d,idat)[0]if idat is not None else 0);deltas+=int(bool(d[delta]))if delta is not None else 0;dicts+=1
out=schema+b''.join(pieces)+eos;table=pa.ipc.open_stream(pa.py_buffer(out)).read_all()
assert table.to_pylist()==expected
source['dictionaryIDs']=sorted(ids);source['dictionaryMessages']=dicts;source['deltaMessages']=deltas;source['supported']=True
source['mergedSHA']=hashlib.sha256(out).hexdigest();source['mergedBytes']=len(out)
(p/'fixture.json').write_text(json.dumps(source,indent=1)+'\n')
print('actual full replacement dictionary streams',dicts,'ids',sorted(ids),'deltas',deltas,'rows',table.num_rows,'raw streams',source['sourceBytes'],'merged',len(out),'exact',True)
