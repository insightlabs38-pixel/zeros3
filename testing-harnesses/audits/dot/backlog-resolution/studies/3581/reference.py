import pathlib,sys,json,hashlib,statistics,zstandard as zstd
p=pathlib.Path(__file__).parent.parent/'3580/out/producers.json';src=json.load(open(p));rows=src['objects'];data=[]
c=zstd.ZstdCompressor(level=3,write_checksum=True);dc=zstd.ZstdDecompressor();sha=lambda b:hashlib.sha256(b).hexdigest()
for o in rows:
 b=pathlib.Path(o['raw']).read_bytes();assert len(b)==o['size'] and sha(b)==o['sha'];data.append(b)
catalog=json.dumps(dict(root=src['root'],objects=[{k:v for k,v in o.items()if k!='raw'}for o in rows]),sort_keys=True,separators=(',',':')).encode()
cat=c.compress(catalog);assert dc.decompress(cat)==catalog
# Actual group objects are intentionally not a Nix-standard transport representation.
def arm(target):
 bins=[];extent=[];payload=bytearray();members=[]
 def flush():
  if not payload:return
  frame=c.compress(payload);idx=len(bins);bins.append((frame,sha(frame),sha(payload),len(payload)))
  for k,o,n in members:extent.append((k,idx,o,n))
  payload.clear();members.clear()
 for k,b in enumerate(data):
  if target==0 or len(b)>target:
   flush();payload.extend(b);members.append((k,0,len(b)));flush()
  else:
   if len(payload)+len(b)>target:flush()
   off=len(payload);payload.extend(b);members.append((k,off,len(b)))
 flush();extent.sort()
 requested=[];body=[]
 for k,idx,off,n in extent:
  wire,wh,rh,rl=bins[idx];assert sha(wire)==wh;plain=dc.decompress(wire,max_output_size=rl);assert sha(plain)==rh and plain[off:off+n]==data[k]
  requested.append((len(wire)+80+24)/n);body.append(len(wire))
 # Common compressed manifest + 24-byte object position records + 80-byte frame offsets/length&hashes.
 return dict(group_target=target,frames=len(bins),body=sum(len(b[0])for b in bins),metadata=len(cat)+len(extent)*24+len(bins)*80,whole=sum(len(b[0])for b in bins)+len(cat)+len(extent)*24+len(bins)*80,all_cold_body=sum(body),median_amplification=statistics.median(requested),p95_amplification=sorted(requested)[(len(requested)*95+99)//100-1],max_amplification=max(requested))
res=[arm(n)for n in (0,512,1024,2048,4096,16384,65536)]
print(json.dumps(dict(closure_nodes=len(rows),logical=sum(map(len,data)),manifest_raw=len(catalog),manifest_comp=len(cat),results=res),indent=2))
