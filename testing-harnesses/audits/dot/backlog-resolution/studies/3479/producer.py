import pathlib,sys,os,subprocess,hashlib,json,re
base=pathlib.Path(sys.argv[1]);d=base/'zs-verity3476';exe=d/'root/usr/sbin/veritysetup';env=dict(os.environ,LD_LIBRARY_PATH=str(d/'root/usr/lib/x86_64-linux-gnu')+':'+str(d/'root/lib/x86_64-linux-gnu'),LC_ALL='C')
p=base/'zs-erofs3448/sparse3472/source/sparse.bin';sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest();rows=[]
for salt in ('-','0123456789abcdef00112233445566778899aabbccddeeff1020304050607080'):
 outputs=[]
 for i in (1,2):
  h=d/f'actual-sparse-{salt[:3]}-{i}.hash';h.unlink(missing_ok=True);h.touch();opts=['--no-superblock','--format=1','--hash=sha256','--salt='+salt,'--data-block-size=4096','--hash-block-size=4096']
  q=subprocess.run([str(exe),*opts,'format',str(p),str(h)],env=env,capture_output=True,check=True,text=True);root=re.search(r'Root hash:\s*([0-9a-f]+)',q.stdout).group(1);subprocess.run([str(exe),*opts,'verify',str(p),str(h),root],env=env,capture_output=True,check=True);outputs.append((root,sha(h),h.stat().st_size))
 assert outputs[0]==outputs[1];rows.append(dict(salt=salt,root_hash=outputs[0][0],hash_sha=outputs[0][1],hash_size=outputs[0][2],hash_file=f'actual-sparse-{salt[:3]}-1.hash',data_sha=sha(p),data_size=p.stat().st_size,host_allocated=p.stat().st_blocks*512))
print(json.dumps(dict(rows=rows),indent=2))
