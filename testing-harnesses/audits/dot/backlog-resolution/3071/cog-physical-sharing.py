import pathlib,sys,json,hashlib,collections
root=pathlib.Path(sys.argv[1]);rows=json.load(open('studies/3065/out/result.json'))+json.load(open('studies/3068/out/result.json'));r={x['file']:x for x in rows}
def sha(b):return hashlib.sha256(b).hexdigest()
raw=[];parts=[];payloads=[];cases=[]
for name in ('tiled-deflate.tif','cog-deflate.tif','sparse-deflate.tif'):
 x=r[name];b=(root/name).read_bytes();assert sha(b)==x['wire_sha'];raw.append(b);spans=[];full={}
 for d in x['ifds']:
  for t in d['tiles']:
   if t.get('present') is False:continue
   a,z=t['byte_range'];p=b[a:z];assert sha(p)==t['compressed_sha'];spans.append((a,z));payloads.append(p)
   if not d['kind']&1:full[(d['kind'],t['tile'])]=t['compressed_sha']
 pos=0;piece=[]
 for a,z in sorted(spans):
  assert pos<=a<z<=len(b)
  if a>pos:piece.append(b[pos:a])
  piece.append(b[a:z]);pos=z
 if pos<len(b):piece.append(b[pos:]);assert b''.join(piece)==b
 else:assert b''.join(piece)==b
 parts+=piece;cases.append(dict(name=name,wire=len(b),payload_spans=len(spans),full=full,pieces=len(piece)))
comparisons=[]
for i,a in enumerate(cases):
 for b in cases[i+1:]:
  common=set(a['full'])&set(b['full']);equal=sum(a['full'][k]==b['full'][k] for k in common);comparisons.append(dict(a=a['name'],b=b['name'],common_full_tiles=len(common),equal_compressed_tiles=equal,missing_a=len(set(b['full'])-set(a['full'])),missing_b=len(set(a['full'])-set(b['full']))))
def unique(v):return sum(len(x) for x in {sha(p):p for p in v}.values())
print(json.dumps(dict(raw_bytes=sum(map(len,raw)),unique_whole=unique(raw),unique_fixed64k=unique([x[i:i+65536] for x in raw for i in range(0,len(x),65536)]),unique_physical_parts=unique(parts),unique_payload=unique(payloads),payload_total=sum(map(len,payloads)),comparisons=comparisons,files=[{k:v for k,v in x.items() if k!='full'} for x in cases]),indent=2))
