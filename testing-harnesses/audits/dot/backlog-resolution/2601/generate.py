import pathlib,json,hashlib,blosc2,pyarrow as pa
p=pathlib.Path(__file__).parent
rows=json.loads((p.parent/'2596/fixtures.json').read_text());dictionary=json.loads((p.parent/'2597/fixture.json').read_text())
rows=[dictionary if r['name']==dictionary['name'] else r for r in rows]
out=[]
for r in rows:
 a=blosc2.open(r['path'],mode='r',deserialize='safe');schema=a.schunk.meta['batcharray']['arrow_schema'];eos=b'\xff'*4+b'\0'*4
 for first,end in [(1,3),(0,0)]:
  pieces=[];expected=[]
  for q in r['selected']:
   if first<=q['chunk']<end:
    b=a.schunk.get_vlblock(q['chunk'],q['block']);assert b.startswith(schema) and b.endswith(eos);pieces.append(b[len(schema):-8]);expected.extend(pa.ipc.open_stream(pa.py_buffer(b)).read_all().to_pylist())
  raw=schema+b''.join(pieces)+eos;tab=pa.ipc.open_stream(pa.py_buffer(raw)).read_all();assert tab.to_pylist()==expected
  out.append(dict(name=r['name'],first=first,end=end,rows=len(expected),bytes=len(raw),sha=hashlib.sha256(raw).hexdigest()))
  print(r['name'],first,end,'rows',len(expected),'bytes',len(raw),'exact')
(p/'fixtures.json').write_text(json.dumps(out,indent=2)+'\n')
