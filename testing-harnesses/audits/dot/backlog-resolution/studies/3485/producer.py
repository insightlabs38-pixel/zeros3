import pathlib,sys,os,subprocess,hashlib,json,re,struct,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-verity3476';exe=d/'root/usr/sbin/veritysetup';env=dict(os.environ,LD_LIBRARY_PATH=str(d/'root/usr/lib/x86_64-linux-gnu')+':'+str(d/'root/lib/x86_64-linux-gnu'),LC_ALL='C')
r=base/'zs-erofs3448';cases=[('compact',r/'compact-1.img',4096,4096),('split',r/'split3453/index-1.img',512,512),('sparse-mixed',r/'sparse3467/custom-a.idx',512,4096),('one',d/'one-block.bin',4096,4096)]
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
rows=[]
for name,p,db,hb in cases:
 size=p.stat().st_size;offset=(size+hb-1)//hb*hb;assert size%db==0
 for salt in ('-','0123456789abcdef00112233445566778899aabbccddeeff1020304050607080'):
  results=[]
  for i in (1,2):
   q=d/f'combined-{name}-{salt[:3]}-{i}.img';shutil.copyfile(p,q);opts=['--format=1','--hash=sha256','--salt='+salt,'--data-block-size='+str(db),'--hash-block-size='+str(hb),'--data-blocks='+str(size//db),'--hash-offset='+str(offset),'--uuid=12345678-1234-5678-9abc-def012345678']
   z=subprocess.run([str(exe),*opts,'format',str(q),str(q)],env=env,capture_output=True,check=True,text=True);root=re.search(r'Root hash:\s*([0-9a-f]+)',z.stdout).group(1)
   subprocess.run([str(exe),'--hash-offset='+str(offset),'verify',str(q),str(q),root],env=env,capture_output=True,check=True)
   data=q.read_bytes();assert data[:size]==p.read_bytes()and not any(data[size:offset]);superblock=data[offset:offset+hb];assert superblock[:8]==b'verity\0\0' and struct.unpack_from('<II',superblock,8)==(1,1)and superblock[16:32]==bytes.fromhex('12345678123456789abcdef012345678')and superblock[32:64].rstrip(b'\0')==b'sha256';assert struct.unpack_from('<IIQH',superblock,64)==(db,hb,size//db,0 if salt=='-'else len(bytes.fromhex(salt)))
   assert not any(superblock[82:88])and not any(superblock[88+(0 if salt=='-'else len(bytes.fromhex(salt))):])
   tree=data[offset+hb:];results.append((root,sha(q),len(data),hashlib.sha256(superblock).hexdigest(),hashlib.sha256(tree).hexdigest(),len(tree)))
  assert results[0]==results[1];z=results[0];rows.append(dict(name=name,data=str(p.relative_to(base)),data_size=size,data_sha=sha(p),data_block=db,hash_block=hb,hash_offset=offset,salt=salt,root_hash=z[0],combined_file=f'combined-{name}-{salt[:3]}-1.img',combined_sha=z[1],combined_size=z[2],superblock_sha=z[3],tree_sha=z[4],tree_size=z[5]))
print(json.dumps(dict(rows=rows,producer='veritysetup2.7.5 actual combined data+superblock+hash tree format and userspace verify; two fresh byte-identical per profile'),indent=2))
