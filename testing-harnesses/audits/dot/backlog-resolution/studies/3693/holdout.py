import hashlib,importlib.util,json,os,pathlib,random,subprocess,sys,tempfile
base=pathlib.Path(sys.argv[1]); ref=pathlib.Path(__file__).resolve().parent.parent/'3691/reference.py'
spec=importlib.util.spec_from_file_location('verityref',ref);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
root=base/'zs-fsverity3499/root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu'));rng=random.Random(3693)
rows=[]
with tempfile.TemporaryDirectory(prefix='zs-fsverity-3693-',dir=base) as d:
 d=pathlib.Path(d)
 for i,(block,alg) in enumerate((b,a) for b in (1024,4096,8192,16384,65536) for a in ('sha256','sha512')):
  fan=block//hashlib.new(alg).digest_size
  for profile in ('empty-tail','mixed-boundary','repeat-dense'):
   size=(fan*2+3)*block+17; p=d/'source'; salt=bytes(rng.getrandbits(8) for _ in range(19))
   with p.open('wb') as f:
    f.truncate(size)
    if profile=='mixed-boundary':
     for offset in (1,fan*block-3,fan*block+7,(fan*2+1)*block-2,size-15):
      f.seek(offset);f.write(bytes(rng.getrandbits(8) for _ in range(min(23,size-offset))))
    elif profile=='repeat-dense':
     value=rng.randbytes(block)
     f.seek(0)
     for _ in range(fan*2+3):f.write(value)
     f.write(value[:17])
   tree=d/'tree';desc=d/'desc';tree.unlink(missing_ok=True);desc.unlink(missing_ok=True)
   result=subprocess.run([str(root/'usr/bin/fsverity'),'digest',str(p),f'--hash-alg={alg}',f'--block-size={block}',f'--salt={salt.hex()}',f'--out-merkle-tree={tree}',f'--out-descriptor={desc}'],env=env,capture_output=True,text=True)
   actual,levels,reads,calls=m.construct(size,block,alg,salt,p)
   if result.returncode==0:
    assert actual==desc.read_bytes();m.tree_check(levels,block,tree)
    assert hashlib.new(alg,actual).hexdigest()==result.stdout.split()[0].split(':')[-1]
   # Separate dense block-by-block oracle verifies the geometry even when external version refuses it.
   h=lambda x:hashlib.new(alg,salt.ljust(hashlib.new(alg).block_size,b'\0')+x).digest()
   with p.open('rb') as f:
    sums=[]
    while buf:=f.read(block):sums.append(h(buf.ljust(block,b'\0')))
   original=[]
   while len(sums)>1:
    blocks=[b''.join(sums[i:i+fan]).ljust(block,b'\0') for i in range(0,len(sums),fan)]
    original.append(blocks);sums=[h(b) for b in blocks]
   assert actual[16:16+len(sums[0])]==sums[0]
   for a,b in zip(levels,original):assert [v for v,n in a for _ in range(n)]==b
   with p.open('rb') as f:sha=hashlib.file_digest(f,'sha256').hexdigest()
   rows.append(dict(profile=profile,algorithm=alg,block=block,size=size,source_sha=sha,ref_exact=True,external_exit=result.returncode,external_error=result.stderr.strip(),read_bytes=reads,hash_calls=calls,tree_blocks=sum(len(v) for v in original),tree_runs=sum(len(v) for v in levels)))
print(json.dumps(dict(rows=rows),indent=2))
