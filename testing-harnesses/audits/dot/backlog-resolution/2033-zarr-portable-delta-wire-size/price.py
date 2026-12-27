import pathlib,json,hashlib,base64,gzip
d=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-resume/studies/2011');m=json.loads((base/'results.json').read_text());old=base/'data/t5-zstd-base';new=base/'data/t5-zstd-edit'
source={'tree':'019c88bb-1111-7777-8888-111111111111','generation':1,'commitment':'a'*64}
def text(b):return base64.b64encode(b).decode()
arms={}
for reuse in [False,True]:
 ops=[];literal=0;refs=0
 for z in m['changed']:
  if z.get('delete'):ops.append(dict(op='remove',path=z['path']));continue
  a=(old/z['path']).read_bytes();b=(new/z['path']).read_bytes();assert hashlib.sha256(b).hexdigest()==z['sha256']
  spans=[]
  if not reuse:spans=[(0,len(b),dict(data=text(b)))];literal+=len(b)
  else:
   for r in z['plan']:
    o,n,at=r['offset'],r['length'],r['destination']
    if r['source']=='old':v=a[o:o+n];assert hashlib.sha256(v).hexdigest()==r['sha256'];op=dict(from_=dict(source,path=z['path']),offset=o,length=n);op['from']=op.pop('from_');refs+=n
    else:v=b[at:at+n];assert hashlib.sha256(v).hexdigest()==r['sha256'];op=dict(data=text(v));literal+=n
    spans.append((at,n,op))
   for at,h in z['literal']:
    v=bytes.fromhex(h);spans.append((at,len(v),dict(data=text(v))));literal+=len(v)
  spans.sort();out=bytearray()
  for at,n,op in spans:
   assert at==len(out);v=a[op['offset']:op['offset']+op['length']] if 'from'in op else base64.b64decode(op['data']);assert len(v)==n;out.extend(v)
  assert out==b;ops.append(dict(op='compose',path=z['path'],all=True,sha256=z['sha256'],ranges=[v[2]for v in spans]))
 raw=b''.join((json.dumps(o,separators=(',',':'))+'\n').encode()for o in ops);compressed=gzip.compress(raw,mtime=0);arms[str(reuse)]=dict(operations=len(ops),literal=literal,old_refs=refs,jsonl=len(raw),gzip=len(compressed),sha256=hashlib.sha256(raw).hexdigest())
 print(reuse,arms[str(reuse)])
(d/'results.json').write_text(json.dumps(arms,indent=2)+'\n')
