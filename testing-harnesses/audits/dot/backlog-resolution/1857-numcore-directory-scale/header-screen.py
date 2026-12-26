import hashlib, json, bisect, random, pathlib, sys
p=pathlib.Path(sys.argv[1]); raw=p.read_bytes(); data0=len(raw)+8
length=int(sys.argv[2]); header=json.loads(raw)
rows=sorted((data0+int(t['data_offsets'][0]),data0+int(t['data_offsets'][1])) for k,t in header.items() if k!='__metadata__')
prev=0; gaps=0
for a,b in rows:
    if not prev<=a<=b<=length: raise ValueError('invalid ordered interval')
    gaps+=a-prev; prev=b
gaps+=length-prev
ends=[b for a,b in rows]; rng=random.Random(75)
queries=[rng.randrange(max(1,length-4096)) for _ in range(4096)]
counts=[bisect.bisect_right(ends,q) for q in queries]
print(json.dumps(dict(header_sha256=hashlib.sha256(raw).hexdigest(),header_bytes=len(raw),file_bytes=length,tensors=len(rows),gaps=gaps,scan_mean=sum(counts)/len(counts),scan_p95=sorted(counts)[int(.95*len(counts))],max_scan=max(counts),anchor64_count=(len(rows)+63)//64,anchor64_residual_mean=sum(x%64 for x in counts)/len(counts)),indent=2))
