import pathlib,sys,os,hashlib,subprocess,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-fsverity3499';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu'))
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
for name,b in [('empty.bin',b''),('one.bin',b'x'),('two.bin',b'x\0'),('page.bin',b'x'+bytes(4095))]:(d/name).write_bytes(b)
sources={'empty':d/'empty.bin','one':d/'one.bin','two':d/'two.bin','page':d/'page.bin','go':pathlib.Path('/tmp/zs-base235/zeros3.go'),'model':base/'zs-training3490-a/91-5/state.safetensors','erofs':base/'zs-erofs3448/hybrid3495-original-a.img','sparse':base/'zs-erofs3448/sparse3472/source/sparse.bin'}
rows=[]
for name,p in sources.items():
 for alg in ['sha256','sha512']:
  for block in [1024,4096]:
   for salt in ['', '0123456789abcdef00112233445566778899aabbccddeeff1020304050607080']:
    stem=f'{name}-{alg}-{block}-'+('salt' if salt else 'none')
    values=[]
    for i in [1,2]:
     merkle=d/f'{stem}-{i}.merkle';desc=d/f'{stem}-{i}.desc';merkle.unlink(missing_ok=True);desc.unlink(missing_ok=True)
     cmd=[str(root/'usr/bin/fsverity'),'digest',str(p),f'--hash-alg={alg}',f'--block-size={block}',f'--out-merkle-tree={merkle}',f'--out-descriptor={desc}']
     if salt:cmd.append('--salt='+salt)
     out=subprocess.check_output(cmd,env=env,text=True);digest=out.split()[0].split(':')[-1]
     if not merkle.exists():merkle.write_bytes(b'')
     values.append((digest,sha(merkle),sha(desc),merkle.stat().st_size))
    assert values[0]==values[1];digest,ms,ds,ml=values[0]
    rows.append(dict(name=name,source=str(p),size=p.stat().st_size,source_sha=sha(p),algorithm=alg,block=block,salt=salt,digest=digest,tree=f'{stem}-1.merkle',tree_size=ml,tree_sha=ms,descriptor=f'{stem}-1.desc',descriptor_sha=ds))
print(json.dumps(dict(producer='Debian fsverity 1.6-1.2',rows=rows),indent=2))
