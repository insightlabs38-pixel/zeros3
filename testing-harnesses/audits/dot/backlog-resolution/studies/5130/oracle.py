"""Independent source ordering and nested frame witness, no Go engine calls."""
import hashlib,gzip,json,collections,pathlib,struct
ROOT=pathlib.Path(__file__).resolve().parents[2]
p=ROOT/'fixtures/pypi4979/events.jsonl.gz'
assert hashlib.sha256(p.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
groups=collections.defaultdict(list)
with gzip.open(p,'rt') as f:
 for row in f:
  x=json.loads(row);groups[x['project'],x['t']//86400000000].append(x)
def uv(x):
 out=bytearray()
 while x>=128:out.append(x%128+128);x//=128
 out.append(x);return bytes(out)
def field(b):return uv(len(b))+b
def encode(st,rs):
 cols=[bytes([st])+uv(len(rs)), b''.join(field(v['id'].encode()) for v in rs),b''.join(field(v['filename'].encode()) for v in rs),b''.join(struct.pack('<Q',v['v']) for v in rs),b''.join(struct.pack('<q',v['t']) for v in rs),b''.join(field(v['sha256'].encode()) for v in rs)]
 return b'NR1'+b''.join(map(field,cols))
h=hashlib.sha256();nr=0
for _,v in sorted(groups.items()):
 for i in range(0,len(v),256):h.update(encode(2,v[i:i+256]));nr+=1
for s in range(3):h.update(encode(s,[]))
print(json.dumps(dict(groups=len(groups),events=sum(map(len,groups.values())),rows=nr,synthetic_presence_controls=3,canonical_sha=h.hexdigest())))
