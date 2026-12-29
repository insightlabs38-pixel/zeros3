import pathlib,sys,os,json,subprocess,hashlib,urllib.parse,gzip,bz2,lzma
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
top=json.load(open(pathlib.Path(__file__).parent.parent/'3580/out/producers.json'))['root'];plain=d/'listing3587-none'
rows=[]
for codec in ('gzip','zstd','xz','bzip2'):
 cache=d/f'listing3592-b-{codec}';cache.mkdir(exist_ok=True)
 uri='file://'+str(cache)+'?compression=none&write-nar-listing=true&ls-compression='+codec+'&store='+urllib.parse.quote(str(d/'store'),safe='/')
 p=subprocess.run([str(root/'usr/bin/nix'),'copy','--offline','--to',uri,top],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 rec=dict(codec=codec,exit=p.returncode,warning='unknown setting' in p.stderr.decode(errors='replace').lower(),listings=[],warning_text=[x for x in p.stderr.decode(errors='replace').splitlines() if 'unknown setting' in x.lower()])
 if p.returncode==0:
  for f in sorted(cache.glob('*.ls')):
   raw=f.read_bytes();exp=(plain/f.name).read_bytes()
   if raw==exp:kind='plain';out=raw
   elif raw[:2]==b'\x1f\x8b':kind='gzip';out=gzip.decompress(raw)
   elif raw[:4]==b'\x28\xb5\x2f\xfd':kind='zstd';out=subprocess.check_output(['zstd','-dc'],input=raw)
   elif raw[:6]==b'\xfd7zXZ\x00':kind='xz';out=lzma.decompress(raw)
   elif raw[:3]==b'BZh':kind='bzip2';out=bz2.decompress(raw)
   else:raise AssertionError((codec,raw[:8]))
   assert out==exp
   rec['listings'].append(dict(file=f.name,kind=kind,wire=len(raw),wire_sha=hashlib.sha256(raw).hexdigest(),expanded=len(out),expanded_sha=hashlib.sha256(out).hexdigest()))
  assert len(rec['listings'])==42
 else:rec['error']=p.stderr.decode(errors='replace')[-500:]
 rows.append(rec)
print(json.dumps(rows,indent=2))
