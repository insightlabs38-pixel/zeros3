import pathlib,sys,json,hashlib
p=pathlib.Path(sys.argv[1]);m=json.load(open('studies/3361/out/result.json'));raw=(p/'ext2.raw').read_bytes();out=[]
for r in m['results']:
 b=(p/r['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==r['sha'];g=r['geometry'];host=2560 if g['type']=='dynamic' else 8*1048576 if g['type']=='standalone-vhdx' else 0;n=min(g['virtual'],g['allocated']);guest=raw+bytes(max(0,g['virtual']-len(raw)));assert b[host:host+n]==guest[:n]
 for block in (512,4096,65536):
  eligible=0;nonzero=0
  if host%block==0:
   eligible=n//block*block;nonzero=sum(min(block,eligible-i)for i in range(0,eligible,block)if any(guest[i:i+block]))
  base=sum(min(block,len(b)-i)for i in range(0,len(b),block)if any(b[i:i+block]));out.append(dict(file=r['file'],block=block,guest=n,host_offset=host,aligned_clone_bytes=eligible,nonzero_original_bytes=base,nonzero_eligible_bytes=nonzero,residual_nonzero_bytes=base-nonzero,exact_mapped=True))
print(json.dumps(out,indent=2))
