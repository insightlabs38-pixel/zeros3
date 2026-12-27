from pathlib import Path
import hashlib,json,struct,tarfile,random,zstandard
d=Path(__file__).parent
root=Path('/tmp/zs-resume/oci-fixtures')
z=root/'0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst';tar=z.with_suffix('.tar')
m=root/'e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6.json'
sha=lambda b:'sha256:'+hashlib.sha256(b).hexdigest()
assert sha(m.read_bytes())=='sha256:'+m.stem
desc=json.loads(m.read_bytes())['layers'][0];size=desc['size'];assert size==z.stat().st_size
with z.open('rb') as f:
 f.seek(size-48);footer=f.read(48);off,n,raw,typ,magic=struct.unpack('<4Q8s',footer[8:]);assert magic==b'GnUlInUx' and typ==1
 f.seek(off);toc=zstandard.ZstdDecompressor().decompress(f.read(n),max_output_size=raw)
assert sha(toc)==desc['annotations']['io.containers.zstd-chunked.manifest-checksum']
entries={x['name']:x for x in json.loads(toc)['entries'] if x['type']=='reg' and x.get('size',0)}
offsets=sorted(x['offset'] for x in entries.values());ends={v:offsets[i+1] if i+1<len(offsets) else off-8 for i,v in enumerate(offsets)}
with tarfile.open(tar) as t:ref={x.name:t.extractfile(x).read() for x in t if x.isfile()}
# Exact frame consumption is measured offline; a cold client cannot infer
# it merely from TOC without reading the frame or trusting a separate receipt.
frame_bytes={}
with z.open('rb') as f:
 for name,e in entries.items():
  a=e['offset'];f.seek(a);span=f.read(ends[a]-a)
  dec=zstandard.ZstdDecompressor().decompressobj();p=dec.decompress(span)
  assert dec.eof and p[:e['size']]==ref[name] and sha(p[:e['size']])==e['digest']
  frame_bytes[name]=len(span)-len(dec.unused_data)
rng=random.Random(2235)
names=sorted(entries)
cohorts={
 'shell_and_loader':['bin/busybox','lib/ld-musl-x86_64.so.1'],
 'tls_runtime':['lib/libcrypto.so.1.1','lib/libssl.so.1.1','etc/ssl/cert.pem'],
 'config':[n for n in names if n.startswith('etc/') and entries[n]['size']<4096],
 'apk_metadata':[n for n in names if n.startswith('etc/apk/') or n.startswith('lib/apk/')],
 'random5':rng.sample(names,5),'random20':rng.sample(names,20),'all':names}
def merge(spans,gap):
 out=[]
 for a,b in sorted(spans):
  if out and a-out[-1][1]<=gap:out[-1]=(out[-1][0],max(out[-1][1],b))
  else:out.append((a,b))
 return out
rows=[]
for label,selection in cohorts.items():
 base=[(entries[k]['offset'],ends[entries[k]['offset']]) for k in selection]
 for gap in [0,4096,65536,524288,None]:
  spans=[(0,size)] if gap is None else merge(base,gap)
  data=[];nread=0
  with z.open('rb') as f:
   for a,b in spans:f.seek(a);v=f.read(b-a);assert len(v)==b-a;nread+=len(v);data.append((a,b,v))
  for k in selection:
   e=entries[k];a=e['offset'];b=ends[a]
   v=next(v[a-x:b-x]for x,y,v in data if x<=a and y>=b)
   dec=zstandard.ZstdDecompressor().decompressobj();p=dec.decompress(v)[:e['size']]
   assert sha(p)==e['digest']==e['chunkDigest'] and p==ref[k]
  row={'cohort':label,'files':len(selection),'gap':gap,'read':nread,'calls':len(spans),'useful':sum(entries[k]['size']for k in selection),'exact_consumed_offline':sum(frame_bytes[k]for k in selection),'metadata_cold':0 if gap is None else 7757,'metadata_calls':0 if gap is None else 3}
  rows.append(row)
(d/'results.json').write_text(json.dumps(rows,indent=1)+'\n')
for label in cohorts:
 subset=[x for x in rows if x['cohort']==label]
 # model: 5ms RTT at 20 and 200 Mb/s; bytes equivalent per request.
 bests=[]
 for bw in (20,200):
  cost=bw*1e6/8*.005
  best=min(subset,key=lambda x:x['read']+x['metadata_cold']+(x['calls']+x['metadata_calls'])*cost)
  warm=min(subset,key=lambda x:x['read']+x['calls']*cost)
  bests.append((bw,'cold',best['gap'],best['read'],best['calls'],'warm',warm['gap'],warm['read'],warm['calls']))
 print(label,[(x['gap'],x['read'],x['calls'])for x in subset], 'model choices',bests)
