"""Independent selected descendant restore with explicit absence."""
import pathlib,sys,json,zlib,hashlib
d=pathlib.Path(sys.argv[1]);stage=sys.argv[2];o=pathlib.Path(sys.argv[3]);o.mkdir(exist_ok=True)
m=json.loads((d/'manifest.json').read_bytes());block=m['block'];sha=lambda b:hashlib.sha256(b).hexdigest()
assert stage=='base' or stage in m['targets']
unknown={tuple(x)for x in m['unknown']}
def read(x):
 q=(d/x['path']).read_bytes();assert sha(q)==x['wire_sha']
 z=zlib.decompressobj();v=z.decompress(q,x['length']+1);assert len(v)==x['length']and z.eof and not z.unused_data and not z.unconsumed_tail and sha(v)==x['sha'];return v
for f,t in (m['parent'] if stage=='base' else m['targets'][stage]).items():
 assert f in ('db.sqlite','db.sqlite-wal')
 n=t['size'];parts=[]
 for i in range((n+block-1)//block):
  k=str(i);edit=t.get('edits',{}).get(k);base=m['parent'][f]['known'].get(k)
  if edit is not None:v=read(edit)
  elif (f,i) in unknown:raise ValueError('parent extent unavailable')
  elif base is not None:v=read(base)
  else:raise ValueError('missing source extent')
  assert len(v)==min(block,n-i*block);parts.append(v)
 b=b''.join(parts);assert len(b)==n
 if stage!='base':assert sha(b)==t['sha']
 (o/f).write_bytes(b)
