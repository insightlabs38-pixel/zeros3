"""Generate deterministic Git packs without writing to the ZeroS3 checkout."""
from pathlib import Path
import random, subprocess, sys, os, hashlib
repo=Path(sys.argv[1]).resolve(); pin=sys.argv[2]; out=Path(sys.argv[3]).resolve()
env={k:v for k,v in os.environ.items() if not k.startswith('GIT_')}
env.update(GIT_CONFIG_NOSYSTEM='1',GIT_CONFIG_GLOBAL='/dev/null',LC_ALL='C')
def git(p,*args,stdin=None,stdout=subprocess.PIPE):
 return subprocess.run(['git','-C',str(p),*args],input=stdin,stdout=stdout,stderr=subprocess.PIPE,env=env,check=True).stdout
def synth(kind, n):
 rng=random.Random(420047+len(kind))
 reference=rng.randbytes(65536)
 for i in range(n):
  if kind=='delta':
   b=bytearray(reference)
   for k in range(8):
    j=(i*743+k*1999)%65500
    b[j:j+23]=rng.randbytes(23)
   yield b
  elif kind=='big':
   yield rng.randbytes((512<<10)+(i*8359)%127000)
  else:
   yield b'git pack read-window fixture\n'+i.to_bytes(4,'little')+rng.randbytes(16+(i*3709)%240)
def target(name, fmt, rows, n, window):
 p=out/('repo-'+name)
 p.mkdir()
 git(p,'init','-q','--bare','--object-format='+fmt)
 marks=out/(name+'.marks')
 wire=bytearray()
 for i,payload in enumerate(rows,1):
  wire.extend(f'blob\nmark :{i}\ndata {len(payload)}\n'.encode())
  wire.extend(payload);wire.append(10)
 wire.extend(b'done\n')
 git(p,'fast-import','--quiet','--force','--export-marks='+str(marks),stdin=wire)
 seq=[v.split()[1] for v in marks.read_text().splitlines()]
 assert len(seq)==n and len(set(seq))==n,(name,len(seq))
 pack(name,p,seq,window,path='sequence.bin')
def pack(name,p,seq,window,path=None):
 obj='\n'.join(oid+(' '+path if path is not None else '') for oid in seq)+'\n'
 f=out/(name+'.pack'); idx=out/(name+'.idx')
 with f.open('wb') as h:
  git(p,'pack-objects','--stdout','--threads=1','--depth=32','--window='+str(window),'--compression=6','--no-reuse-delta','--no-reuse-object','--delta-base-offset',stdin=obj.encode(),stdout=h)
 git(p,'index-pack','--strict','-o',str(idx),str(f))
 v=git(p,'verify-pack','-v',str(idx)).decode()
 (out/(name+'.verify')).write_text(v)
 for z in (f,idx):
  print(hashlib.sha256(z.read_bytes()).hexdigest(),z.name,z.stat().st_size)
for name,fmt,kind,n,w in [('tiny','sha1','tiny',2048,0),('tiny256','sha256','tiny',512,0),('delta','sha1','delta',192,32),('big','sha1','big',12,0)]:
 target(name,fmt,synth(kind,n),n,w)
src=git(repo,'rev-list','--objects','--max-count=24',pin,'--','zeros3.go').decode()
blobs=list(dict.fromkeys(line.split()[0] for line in src.splitlines() if line.endswith(' zeros3.go')))
assert 6<=len(blobs)<=24, len(blobs)
pack('authentic',repo,blobs,16,path='zeros3.go')
