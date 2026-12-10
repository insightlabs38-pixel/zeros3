from pathlib import Path
import hashlib,io,os,subprocess,tarfile
m=Path(__file__).resolve().parent
for name in ('libarchive','git'):
 source=m.parent/'ma808'/'inputs'/f'{name}.tar.gz'
 out=m/'source'/'testing-harnesses'/'z3'/'gitz3'/'testdata'
 out.mkdir(parents=True,exist_ok=True)
 repo=m/'tmp'/name;repo.mkdir(exist_ok=True)
 subprocess.check_call(['git','-C',repo,'init','-q','--object-format=sha1'])
 with tarfile.open(source,'r:gz') as arc:
  entries=sorted((x for x in arc.getmembers() if x.isfile() and 4096<=x.size<=128<<10 and x.name.endswith(('.c','.h','.txt','.md','.rst'))),key=lambda x:x.name)
  step=max(1,len(entries)//64)
  entries=entries[::step][:64]
  blobs=io.BytesIO();want=[]
  for i,e in enumerate(entries):
   payload=arc.extractfile(e).read()
   for v in range(16):
    off=(v*991)%(len(payload)-16)
    p=payload[:off]+f'/* version {i:02d}-{v:02d} */'.encode()+payload[off+16:]
    dig=hashlib.sha1(b'blob '+str(len(p)).encode()+b'\0'+p).hexdigest()
    want.append(f'{dig} dirs/{i:03d}/version-{v:02d}.{e.name.rsplit(".",1)[-1]}\n')
    blobs.write(f'blob\ndata {len(p)}\n'.encode()+p+b'\n')
  blobs.write(b'done\n')
 subprocess.run(['git','-C',repo,'fast-import','--quiet','--done'],input=blobs.getvalue(),check=True)
 request=''.join(want).encode()
 for variant in ('ofs','ref'):
  d=out/f'{name}-{variant}.pack'
  argv=['git','-C',repo,'pack-objects','--stdout','--window=32','--depth=32','--threads=1','--no-reuse-delta','--no-reuse-object']
  if variant=='ofs': argv.append('--delta-base-offset')
  with d.open('wb') as f: subprocess.run(argv,input=request,stdout=f,check=True)
  verified=subprocess.check_output(['git','-C',repo,'index-pack','--strict',str(d)],text=True).strip()
  print(name,variant,len(entries),len(want),d.stat().st_size,hashlib.sha256(d.read_bytes()).hexdigest(),verified)
