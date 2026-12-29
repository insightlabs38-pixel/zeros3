import pathlib,sys,hashlib,subprocess,json
base=pathlib.Path(sys.argv[1]);root=base/'zs-bcj-fixtures3701';d=base/'zs-bcj-xz3702';d.mkdir(exist_ok=True)
rows=[]
for arch,flt,id in [('arm','arm',7),('ppc64','powerpc',5)]:
 for off in (0,4096,0xfffff000):
  for tail in (0,1,2,3):
   p=root/f'{arch}-{off}-{tail}.raw';raw=p.read_bytes()
   options=['--threads=1','--check=crc64',f'--{flt}=start={off}','--lzma2=dict=64KiB']
   wire=subprocess.check_output(['xz','-c',*options],input=raw)
   assert subprocess.check_output(['xz','-dc'],input=wire)==raw
   name=f'{arch}-{off}-{tail}';path=d/(name+'.xz');path.write_bytes(wire)
   rows.append(dict(name=name,arch=arch,offset=off,filter=id,size=len(raw),path=str(path),raw_sha=hashlib.sha256(raw).hexdigest(),wire_sha=hashlib.sha256(wire).hexdigest()))
 for off in (0,):
  raw=(root/f'{arch}-{off}-0.raw').read_bytes();wire=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=raw)
  assert subprocess.check_output(['xz','-dc'],input=wire)==raw
  name=f'{arch}-none';path=d/(name+'.xz');path.write_bytes(wire)
  rows.append(dict(name=name,arch=arch,offset=0,filter=0,size=len(raw),path=str(path),raw_sha=hashlib.sha256(raw).hexdigest(),wire_sha=hashlib.sha256(wire).hexdigest()))
print(json.dumps(rows,indent=2))
