import json,re,statistics,math,sys,hashlib,time,pathlib
panel=pathlib.Path(sys.argv[1]);raw=pathlib.Path(sys.argv[2]);expected=raw.stem
receipts=[];hash_ns=[]
for _ in range(3):
 t=time.perf_counter_ns();h=hashlib.sha256()
 with raw.open('rb') as f:
  while (b:=f.read(1<<20)):h.update(b)
 assert h.hexdigest()==expected
 hash_ns.append(time.perf_counter_ns()-t)
build=None;idx={};ranges={}
for l in panel.read_text().splitlines():
 if 'gzipseek1065 build ' in l:build=int(re.search(r'ns=(\d+)',l)[1])
 if 'gzipseek1065 index ' in l:
  a=dict(re.findall(r'(\w+)=([^ ]+)',l));idx[int(a['span'])]=int(a['bytes'])
 if 'gzipseek1065 range ' in l:
  a=dict(re.findall(r'(\w+)=([^ ]+)',l));r={k:int(v) if k!='mode' else v for k,v in a.items() if k in ('span','mode','off','compressed_read','ns')};ranges[r['span'],r['off'],r['mode']]=r
assert build and len(idx)==2 and len(ranges)==16
offsets=sorted({k[1] for k in ranges});size=raw.stat().st_size;sh=statistics.median(hash_ns)
mixes={'prefix_only':[1.,0,0,0],'uniform_sample':[.25]*4,'late_heavy':[.05,.15,.4,.4],'mid_end_only':[0,0,.5,.5]}
out=[]
for span,cost in idx.items():
 for name,ws in mixes.items():
  assert abs(sum(ws)-1)<1e-9
  origin=sum(w*ranges[span,o,'origin']['ns'] for o,w in zip(offsets,ws))
  seek=sum(w*ranges[span,o,'checkpoint']['ns'] for o,w in zip(offsets,ws))
  ob=sum(w*ranges[span,o,'origin']['compressed_read'] for o,w in zip(offsets,ws))
  sb=sum(w*ranges[span,o,'checkpoint']['compressed_read'] for o,w in zip(offsets,ws))
  for proof in ('source_rehash_each_restart','already_verified_generation_sensitivity'):
   # Source generation verification is a sensitivity, not a proposed skip.
   start_ns=sh if proof=='source_rehash_each_restart' else 0
   start_bytes=(size if proof=='source_rehash_each_restart' else 0)+cost
   for queries in (1,2,4,8,16):
    # Origin requirement includes same rehash, if it applies to both fresh processes.
    # Additional sidecar store read here is charged conservatively in full at every restart.
    base=start_ns+queries*origin;candidate=start_ns+queries*seek
    cpu_gain=(base-candidate)/1e9
    out.append(dict(span=span,mix=name,proof=proof,queries=queries,orig_mean_ms=origin/1e6,seek_mean_ms=seek/1e6,local_elapsed_saved_s=cpu_gain,
       origin_bytes=queries*ob+(size if proof=='source_rehash_each_restart' else 0),sidecar_and_source_bytes=start_bytes+queries*sb,sidecar_bytes=cost,build_s=build/1e9,
       restarts_to_amortize_build=None if cpu_gain<=0 else math.ceil(build/1e9/cpu_gain)))
print(json.dumps(dict(source_sha=expected,source_bytes=size,full_local_sha_ns=hash_ns,build_ns=build,panels=out),indent=2))
