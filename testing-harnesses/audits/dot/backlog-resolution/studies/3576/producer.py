import pathlib,sys,subprocess,hashlib,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';source=d/'dependent-cache.nar';rows=[]
for check in ('none','crc32','crc64','sha256'):
 p=d/f'checked3576-{check}.xz'
 with p.open('wb')as f:subprocess.run(['xz','-6','--threads=1','--check='+check,'-c',str(source)],stdout=f,check=True)
 raw=subprocess.check_output(['xz','-dc',str(p)]);assert raw==source.read_bytes()
 blocks=[]
 for line in subprocess.check_output(['xz','--robot','--list','-vv',str(p)],text=True).splitlines():
  fields=line.split('\t')
  if fields[0]=='block':blocks.append(dict(offset=int(fields[4]),header=int(fields[11]),coded=int(fields[13])))
 rows.append(dict(name='actual-'+check,path=str(p),wire=p.stat().st_size,raw=len(raw),raw_sha=hashlib.sha256(raw).hexdigest(),blocks=blocks))
print(json.dumps(rows,indent=2))
