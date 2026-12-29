import pathlib,sys,os,subprocess,hashlib,json,re
base=pathlib.Path(sys.argv[1]);d=base/'zs-verity3476';exe=d/'root/usr/sbin/veritysetup';lib=d/'root/usr/lib/x86_64-linux-gnu';env=dict(os.environ,LD_LIBRARY_PATH=str(lib)+':'+str(d/'root/lib/x86_64-linux-gnu'),LC_ALL='C')
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
# Three genuine EROFS image/device sources, plus exact native-output
# geometry controls, both no-salt and deterministic salted profiles.
er=base/'zs-erofs3448';cases=[('compact',er/'compact-1.img',4096,4096),('split',er/'split3453/index-1.img',512,512),('source',er/'split3453/source.tar',512,4096),('sparse-index',er/'sparse3467/custom-a.idx',512,512)]
single=d/'one-block.bin';single.write_bytes((er/'source/tail.bin').read_bytes()[:4096]);cases.append(('one',single,4096,4096))
rows=[]
for name,p,db,hb in cases:
 assert p.stat().st_size%db==0
 for salt in ('-','0123456789abcdef00112233445566778899aabbccddeeff1020304050607080'):
  roots=[];digests=[];lengths=[]
  for k in (1,2):
   h=d/f'{name}-{salt[:3]}-{k}.hash';h.unlink(missing_ok=True);h.touch()
   opts=['--no-superblock','--format=1','--hash=sha256','--salt='+salt,'--data-block-size='+str(db),'--hash-block-size='+str(hb)]
   q=subprocess.run([str(exe),*opts,'format',str(p),str(h)],env=env,capture_output=True,check=True,text=True)
   root=re.search(r'Root hash:\s*([0-9a-f]+)',q.stdout).group(1);subprocess.run([str(exe),*opts,'verify',str(p),str(h),root],env=env,capture_output=True,check=True)
   roots.append(root);digests.append(sha(h));lengths.append(h.stat().st_size)
  assert roots[0]==roots[1]and digests[0]==digests[1]and lengths[0]==lengths[1]
  rows.append(dict(name=name,data=str(p.relative_to(base)),data_sha=sha(p),data_size=p.stat().st_size,data_block=db,hash_block=hb,salt=salt,root_hash=roots[0],hash_file=f'{name}-{salt[:3]}-1.hash',hash_size=lengths[0],hash_sha=digests[0]))
print(json.dumps(dict(producer='veritysetup2.7.5 signed Debian package, version1 no-superblock; two exact independent formats and verify each',rows=rows),indent=2))
