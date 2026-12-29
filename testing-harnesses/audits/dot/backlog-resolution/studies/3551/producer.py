import pathlib,sys,subprocess,hashlib,json,struct,os
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';outdir=d/'zst3551';outdir.mkdir(exist_ok=True)
r=json.load(open(pathlib.Path(__file__).parent.parent/'3550/out/result.json'));z=next(x for x in r['rows']if x['codec']=='zstd')
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
rows=[]
for q in z['objects']:
 p=d/'binary-zstd-a'/q['fields']['URL'];rows.append(dict(name='nix-'+('source'if q['store']==r['source']else 'dependent'),path=str(p),wire=p.stat().st_size,wire_sha=q['wire_sha'],logical=q['nar_bytes'],plain_sha=q['nar_sha']))
for name,p,args,pipe in [('holdout-check',d/'holdout.nar',['-3','--check'],False),('holdout-pipe',d/'holdout.nar',['-9','--no-check'],True),('elf',d/'root/usr/bin/nix',['-5','--check'],False)]:
 a,b=[outdir/(name+'-'+x+'.zst')for x in ('a','b')]
 for dst in (a,b):
  cmd=['zstd','-q','-c']+args
  with dst.open('wb')as out:
   if pipe:
    with p.open('rb')as src:subprocess.run(cmd,stdin=src,stdout=out,check=True)
   else:subprocess.run(cmd+[str(p)],stdout=out,check=True)
 assert sha(a)==sha(b)
 proc=subprocess.Popen(['zstd','-dc',str(a)],stdout=subprocess.PIPE);h=hashlib.sha256();n=0
 while q:=proc.stdout.read(1<<20):h.update(q);n+=len(q)
 assert proc.wait()==0 and n==p.stat().st_size and h.hexdigest()==sha(p)
 rows.append(dict(name=name,path=str(a),wire=a.stat().st_size,wire_sha=sha(a),logical=n,plain_sha=h.hexdigest()))
# Concatenated actual producer frames plus a legal skippable metadata record.
a,b=[pathlib.Path(x['path']).read_bytes()for x in rows[:2]];skip=b'ZeroS3 archive transport reference';p=outdir/'concat.zst';p.write_bytes(a+struct.pack('<II',0x184d2a50,len(skip))+skip+b)
plain=subprocess.check_output(['zstd','-dc',str(p)]);rows.append(dict(name='concat',path=str(p),wire=p.stat().st_size,wire_sha=sha(p),logical=len(plain),plain_sha=hashlib.sha256(plain).hexdigest()))
print(json.dumps(dict(version=subprocess.check_output(['zstd','--version'],text=True).strip(),rows=rows),indent=2))
