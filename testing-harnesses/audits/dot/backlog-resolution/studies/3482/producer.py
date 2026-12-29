import pathlib,sys,os,errno,subprocess,json,hashlib,re
base=pathlib.Path(sys.argv[1]);d=base/'zs-verity3476';source=base/'zs-erofs3448/sparse3472/source/sparse.bin';p=d/'unaligned3482.bin';off=123;length=(64<<20)-4096
with source.open('rb')as f,p.open('wb')as dst:
 dst.truncate(length);at=off
 while at<off+length:
  try:lo=os.lseek(f.fileno(),at,os.SEEK_DATA)
  except OSError as e:
   if e.errno==errno.ENXIO:break
   raise
  hi=os.lseek(f.fileno(),lo,os.SEEK_HOLE);a=max(lo,off);b=min(hi,off+length)
  if a<b:f.seek(a);dst.seek(a-off);dst.write(f.read(b-a))
  at=hi
sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest();exe=d/'root/usr/sbin/veritysetup';env=dict(os.environ,LD_LIBRARY_PATH=str(d/'root/usr/lib/x86_64-linux-gnu')+':'+str(d/'root/lib/x86_64-linux-gnu'),LC_ALL='C')
rows=[]
for salt in ('-','0123456789abcdef00112233445566778899aabbccddeeff1020304050607080'):
 roots=[]
 for i in (1,2):
  h=d/f'unaligned3482-{salt[:3]}-{i}.hash';h.unlink(missing_ok=True);h.touch();opts=['--no-superblock','--format=1','--hash=sha256','--salt='+salt,'--data-block-size=4096','--hash-block-size=4096'];q=subprocess.run([str(exe),*opts,'format',str(p),str(h)],env=env,capture_output=True,check=True,text=True);root=re.search(r'Root hash:\s*([0-9a-f]+)',q.stdout).group(1);subprocess.run([str(exe),*opts,'verify',str(p),str(h),root],env=env,capture_output=True,check=True);roots.append((root,sha(h),h.stat().st_size))
 assert roots[0]==roots[1];rows.append(dict(salt=salt,root_hash=roots[0][0],hash_sha=roots[0][1],hash_size=roots[0][2]))
print(json.dumps(dict(offset=off,length=length,source_sha=sha(source),selected_sha=sha(p),host_selected_allocated=p.stat().st_blocks*512,rows=rows),indent=2))
