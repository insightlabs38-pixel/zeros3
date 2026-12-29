import pathlib,sys,hashlib,subprocess,json,struct
base=pathlib.Path(sys.argv[1]);d=base/'zs-bcj-cross3618';rows=[]
sha=lambda b:hashlib.sha256(b).hexdigest()
for arch,machine in [('arm64',183),('riscv64',243)]:
 p=d/f'gofmt-{arch}-a';b=p.read_bytes();assert b[:6]==b'\x7fELF\x02\x01'and struct.unpack_from('<H',b,18)[0]==machine and b==(d/f'gofmt-{arch}-b').read_bytes()
 off=struct.unpack_from('<Q',b,40)[0];ent,n,stridx=struct.unpack_from('<HHH',b,58);assert ent>=64 and stridx<n
 sh=lambda i:struct.unpack_from('<IIQQQQIIQQ',b,off+i*ent)
 st=sh(stridx);names=b[st[4]:st[4]+st[5]];text=None
 for i in range(n):
  s=sh(i);name=names[s[0]:].split(b'\0',1)[0]
  if name==b'.text':text=b[s[4]:s[4]+s[5]]
 assert text is not None
 for tag,data in [('whole',b),('text',text)]:
  src=d/f'gofmt-{arch}-{tag}.raw';src.write_bytes(data)
  enc={}
  for flag in ('none',arch):
   args=['xz','-6','--threads=1','--check=crc64']
   if flag!='none':args+=['--'+('riscv' if flag=='riscv64' else flag)]
   args+=['--lzma2=dict=8MiB','-c']
   z=subprocess.check_output(args,input=data);assert subprocess.check_output(['xz','-dc'],input=z)==data
   out=d/f'gofmt-{arch}-{tag}-{flag}.xz';out.write_bytes(z)
   enc[flag]=dict(wire=len(z),sha=sha(z),path=str(out))
  rows.append(dict(arch=arch,machine=machine,tag=tag,raw=len(data),raw_sha=sha(data),enc=enc))
print(json.dumps(dict(version=(d/'go-version.txt').read_text().strip(),xz=subprocess.check_output(['xz','--version'],text=True).splitlines()[0],rows=rows),indent=2))
