"""Independent read-only restore from selected local frame directory."""
import pathlib,struct,hashlib,json,zlib,sys
d=pathlib.Path(sys.argv[1]);expected=sys.argv[2];m=json.loads((d/'manifest.json').read_bytes())
assert m['expected_sha']==expected and m['target']==13
fmt=struct.Struct('<BIIII32s32s32s');sha=lambda b:hashlib.sha256(b).digest()
records={(x['cut'],x['shard']):x for x in m['frames']};assert len(records)==len(m['frames'])
cache={};visits=set()
def get(c,s):
 if (c,s) in cache:return cache[c,s]
 row=records[c,s];path=f'{c:02}-{s}.frame';assert row['path']==path
 f=(d/path).read_bytes();assert len(f)==row['size'] and sha(f).hex()==row['sha']
 typ,cut,shard,n,k,rawhash,wirehash,parent=fmt.unpack(f[:fmt.size]);wire=f[fmt.size:]
 assert 0<=typ<=3 and (cut,shard)==(c,s) and len(wire)==k and sha(wire)==wirehash
 z=zlib.decompressobj();v=z.decompress(wire,n+1);assert z.eof and not z.unused_data and not z.unconsumed_tail and len(v)==n
 if typ in (1,3):
  assert n%8==0;step=n//8;o=bytearray(n)
  for i in range(8):o[i::8]=v[i*step:(i+1)*step]
  v=bytes(o)
 if typ in (2,3):
  p=get(c-1,s);assert sha(p)==parent and len(p)==n;v=bytes(a^b for a,b in zip(v,p))
 else:assert parent==bytes(32)
 assert sha(v)==rawhash;cache[c,s]=v;visits.add((c,s));return v
body=b''.join(get(m['target'],s)for s in range(5))
assert sha(body).hex()==expected and visits==records.keys()
print(json.dumps(dict(seed=m['seed'],cut=m['target'],frames=len(visits),bytes=len(body),sha=expected),sort_keys=True))
