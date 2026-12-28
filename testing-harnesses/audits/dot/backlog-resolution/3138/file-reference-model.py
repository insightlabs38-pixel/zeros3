import pathlib,sys,json,hashlib,struct,pyarrow as pa,pyarrow.parquet as pq
sys.path.insert(0,'studies/3064');from ifd import parse,sha
root=pathlib.Path(sys.argv[1]);root.mkdir();sources=pathlib.Path(sys.argv[2]);rows=[];source_sha={}
for x in json.load(open('studies/3110/out/result.json')):
 p=sources/x['file'];b=p.read_bytes();assert sha(b)==x['wire_sha'];source_sha[x['file']]=x['wire_sha'];_,_,_,ds=parse(b)
 for gi,d in enumerate(ds):
  for j,(a,n) in enumerate(zip(d['tags'][324]['values'],d['tags'][325]['values'])):
   payload=b[a:a+n];assert len(payload)==n;rows.append(dict(id=len(rows),file=x['file'],offset=a,size=n,sha=sha(payload),body=payload))
# Deliberately ordinary Arrow struct, no FILE logical annotation claim.
ty=pa.struct([('uri',pa.string()),('offset',pa.int64()),('size',pa.int64()),('content_type',pa.string()),('checksum',pa.string()),('inline',pa.binary())])
out=[]
for mode in ['inline','locator','hybrid']:
 assets=[]
 for x in rows:
  inline=mode=='inline' or mode=='hybrid' and x['size']<=4096
  loc=mode!='inline'
  assets.append(dict(uri=x['file'] if loc else None,offset=x['offset'] if loc else None,size=x['size'] if loc else None,content_type='application/octet-stream',checksum='SHA-256:'+x['sha'],inline=x['body'] if inline else None))
 t=pa.table({'id':pa.array([x['id'] for x in rows],type=pa.int32()),'asset':pa.array(assets,type=ty)});p=root/(mode+'.parquet');pq.write_table(t,p,compression='zstd',row_group_size=128)
 f=pq.ParquetFile(p);assert 'FILE' not in str(f.schema);z=f.read()['asset'].to_pylist();assert z==assets
 # Strict immutable-source resolver only for explicit local allowlist.
 logical=hashlib.sha256();checked=0
 cache={}
 for x,a in zip(rows,z):
  if a['uri'] is not None:
   name=a['uri'];assert name in source_sha and '/' not in name
   if name not in cache:
    b=(sources/name).read_bytes();assert sha(b)==source_sha[name];cache[name]=b
   b=cache[name];assert a['offset']>=0 and a['size']>=0 and a['offset']+a['size']<=len(b);resolved=b[a['offset']:a['offset']+a['size']]
   if a['inline'] is not None:assert a['inline']==resolved
  else:assert a['inline'] is not None;resolved=a['inline']
  assert 'SHA-256:'+sha(resolved)==a['checksum'] and sha(resolved)==x['sha'];logical.update(struct.pack('<Q',len(resolved)));logical.update(resolved);checked+=1
 out.append(dict(mode=mode,file=p.name,wire=p.stat().st_size,wire_sha=sha(p.read_bytes()),rows=checked,logical_sha=logical.hexdigest(),inline_bytes=sum(len(x['inline']) for x in assets if x['inline'] is not None),ordinary_struct=True))
assert len({x['logical_sha'] for x in out})==1
old=(sources/'v0.tif').read_bytes();new=(sources/'v1.tif').read_bytes();bad=sum(1 for x in rows if x['file']=='v0.tif' and x['offset']+x['size']<=len(new) and sha(new[x['offset']:x['offset']+x['size']])!=x['sha'])
print(json.dumps(dict(source_sha=source_sha,source_bytes=sum((sources/p).stat().st_size for p in source_sha),rows=len(rows),logical_bytes=sum(x['size'] for x in rows),distinct_payload_bytes=sum({x['sha']:x['size'] for x in rows}.values()),stale_same_offset_mismatches=bad,modes=out),indent=2))
