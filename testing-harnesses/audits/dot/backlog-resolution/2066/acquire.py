import pathlib,json,hashlib,subprocess,tempfile,os,struct,zlib
d=pathlib.Path(__file__).resolve().parent
for num,alg,hlen in [(2053,'sha1',20),(2054,'sha256',32)]:
 old=pathlib.Path('/tmp/zs-resume/studies')/str(num)
 source=json.loads((old/'manifest.json').read_text())[1]
 raw=pathlib.Path(source['file']).read_bytes()
 assert hashlib.sha256(raw).hexdigest()==source['sha256']
 listing=(old/'object-list.txt').read_bytes()
 expected={l.split()[0].decode() for l in listing.splitlines()}
 with tempfile.TemporaryDirectory(dir=os.environ.get('TMPDIR')) as repo:
  env=dict(os.environ,GIT_CONFIG_NOSYSTEM='1',GIT_CONFIG_GLOBAL='/dev/null')
  def git(*args,**kw):return subprocess.run(['git','--git-dir='+repo,*args],env=env,check=True,**kw)
  git('init','--bare','--object-format='+alg,repo,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  git('index-pack','--stdin','--strict',input=raw,stdout=subprocess.DEVNULL)
  out=d/'data'/f'{alg}-ref-delta.pack'
  with open(out,'wb') as f:
   # Ordinary Git REF_DELTA producer, not handcrafted bytes or changing
   # an existing pack. Disable delta reuse so old OFS entries aren't reused.
   git('pack-objects','--stdout','--threads=1','--window=32','--depth=50','--no-reuse-delta',input=listing,stdout=f,stderr=subprocess.DEVNULL)
  git('index-pack','--strict',str(out),stdout=subprocess.DEVNULL)
  details=git('verify-pack','-v',str(out.with_suffix('.idx')),capture_output=True).stdout.decode()
  (d/'out'/f'{alg}-verify.txt').write_text(details)
  parsed=[line.split() for line in details.splitlines() if len(line.split()) in (5,7) and len(line.split()[0])==hlen*2]
  assert {x[0] for x in parsed}==expected
  b=out.read_bytes();assert b[:4]==b'PACK' and hashlib.new(alg,b[:-hlen]).digest()==b[-hlen:]
  count=struct.unpack('>I',b[8:12])[0];at=12;kinds={}
  for i in range(count):
   x=b[at];at+=1;kind=(x>>4)&7;kinds[kind]=kinds.get(kind,0)+1
   while x&128:x=b[at];at+=1
   if kind==6:
    x=b[at];at+=1
    while x&128:x=b[at];at+=1
   elif kind==7:at+=hlen
   z=zlib.decompressobj();z.decompress(b[at:-hlen])
   assert z.eof
   consumed=len(b)-hlen-at-len(z.unused_data)
   assert consumed>0;at+=consumed
  assert at==len(b)-hlen and count==len(expected) and kinds.get(6,0)==0 and kinds.get(7,0)>0
  assert kinds[7]==sum(len(x)==7 for x in parsed)
  result=dict(mode='ref-delta',git=subprocess.check_output(['git','--version']).decode().strip(),file=str(out),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),objects=count,delta_objects=kinds[7],kind_counts=kinds,source_sha256=source['sha256'])
  (d/f'ref-{num}.json').write_text(json.dumps([result],indent=2))
  print(alg,result)
