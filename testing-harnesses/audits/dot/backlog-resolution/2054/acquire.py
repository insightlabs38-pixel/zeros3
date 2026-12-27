import pathlib,json,hashlib,subprocess,tempfile,os
d=pathlib.Path(__file__).resolve().parent
rows={}
for p in sorted(pathlib.Path('/tmp/zs-resume/studies/2042/data').glob('*/manifest.json')):
 x=json.loads(p.read_text())
 for arm in ['parent','target']:
  for f in x[arm]['files']:
   # Same real file body and name as the corresponding upstream snapshot.
   raw=pathlib.Path(f['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==f['sha256']
   gid=hashlib.sha256(f'blob {len(raw)}\0'.encode()+raw).hexdigest()
   rows.setdefault(gid,(x['pair']+'/'+f['path'],f['file'],f['sha256']))
assert len(rows)>100
results=[]
with tempfile.TemporaryDirectory(dir=os.environ.get('TMPDIR')) as repo:
 env=dict(os.environ,GIT_CONFIG_NOSYSTEM='1',GIT_CONFIG_GLOBAL='/dev/null')
 def git(*args,**kw):return subprocess.run(['git','--git-dir='+repo,*args],env=env,check=True,**kw)
 git('init','--bare','--object-format=sha256',repo,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
 for blob,(name,path,digest) in sorted(rows.items()):
  raw=pathlib.Path(path).read_bytes();assert hashlib.sha256(raw).hexdigest()==digest
  got=git('hash-object','-w','--stdin',input=raw,capture_output=True).stdout.decode().strip();assert got==blob
 listing=''.join(f'{blob} {name}\n' for blob,(name,_,_) in sorted(rows.items())).encode()
 (d/'object-list.txt').write_bytes(listing)
 for mode,opts in [('no-delta',['--window=0','--depth=0']),('delta',['--window=32','--depth=50','--delta-base-offset'])]:
  out=d/'data'/f'{mode}.pack'
  with open(out,'wb') as f:git('pack-objects','--stdout','--threads=1',*opts,input=listing,stdout=f,stderr=subprocess.DEVNULL)
  git('index-pack','--strict',str(out),stdout=subprocess.DEVNULL)
  details=git('verify-pack','-v',str(out.with_suffix('.idx')),capture_output=True).stdout.decode()
  (d/'out'/f'{mode}-verify.txt').write_text(details)
  parsed=[line.split() for line in details.splitlines() if len(line.split()) in (5,7) and len(line.split()[0])==64]
  assert {x[0] for x in parsed}==set(rows),(mode,len(parsed),len(rows))
  result=dict(mode=mode,git=subprocess.check_output(['git','--version']).decode().strip(),file=str(out),bytes=out.stat().st_size,sha256=hashlib.file_digest(open(out,'rb'),'sha256').hexdigest(),objects=len(parsed),delta_objects=sum(len(x)==7 for x in parsed))
  results.append(result)
(d/'manifest.json').write_text(json.dumps(results,indent=2));print(json.dumps(results,indent=2))
