import pathlib,sys,os,subprocess,hashlib,json,urllib.parse,gzip,bz2,lzma,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';sha=lambda b:hashlib.sha256(b).hexdigest()
alphabet='0123456789abcdfghijklmnpqrsvwxyz'
def nix32(b):
 result=[]
 for i in reversed(range((len(b)*8+4)//5)):
  k=i*5;j=k//8;shift=k%8;v=b[j]>>shift
  if j+1<len(b):v|=b[j+1]<<(8-shift)
  result.append(alphabet[v&31])
 return ''.join(result)
def call(*a):return subprocess.check_output([str(tool/a[0]),*map(str,a[1:])],env=env).decode().strip()
source=call('nix-store','--add',base/'zs-erofs3448/source');dep=call('nix','eval','--offline','--impure','--raw','--expr','toString (builtins.toFile "dependent-ref" ("local reference " + toString (builtins.storePath '+json.dumps(source)+') + "\\n"))')
assert call('nix-store','--query','--references',dep)==source and call('nix-store','--query','--references',source)==''
raw={}
for p in (source,dep):
 raw[p]=subprocess.check_output([str(tool/'nix-store'),'--dump',p],env=env)
(d/'dependent-cache.nar').write_bytes(raw[dep])
assert sha(raw[source])==next(r['wire_sha']for r in json.load(open(pathlib.Path(__file__).parent.parent/'3543/out/result.json'))['rows']if r['name']=='original')
def entries(cache):
 rows=[]
 for p in sorted(cache.glob('*.narinfo')):
  text=p.read_text();fields={}
  for line in text.splitlines():
   k,v=line.split(': ',1);assert k not in fields;fields[k]=v
  store=fields['StorePath'];assert store in raw and p.stem==pathlib.Path(store).name.split('-',1)[0]
  url=pathlib.Path(fields['URL']);assert not url.is_absolute() and '..' not in url.parts;wire=(cache/url).read_bytes();codec=fields['Compression']
  if codec=='zstd':expanded=subprocess.check_output(['zstd','-dc',str(cache/url)])
  elif codec=='gzip':expanded=gzip.decompress(wire)
  elif codec=='bzip2':expanded=bz2.decompress(wire)
  elif codec=='xz':expanded=lzma.decompress(wire)
  elif codec=='none':expanded=wire
  else:raise AssertionError(codec)
  assert expanded==raw[store]
  assert fields['NarHash']=='sha256:'+nix32(hashlib.sha256(expanded).digest()) and int(fields['NarSize'])==len(expanded)
  assert fields['FileHash']=='sha256:'+nix32(hashlib.sha256(wire).digest()) and int(fields['FileSize'])==len(wire)
  assert fields['References'].split()==([pathlib.Path(source).name]if store==dep else [])
  assert 'Sig' not in fields
  rows.append(dict(store=store,fields=fields,wire_sha=sha(wire),nar_sha=sha(expanded),narinfo_sha=sha(text.encode()),wire_bytes=len(wire),nar_bytes=len(expanded),raw_narinfo=text))
 assert len(rows)==2;return rows
rows=[]
for codec in ('zstd','xz','gzip','bzip2','none'):
 outputs=[]
 for suffix in ('a','b'):
  cache=d/('binary-'+codec+'-'+suffix)
  if cache.exists():shutil.rmtree(cache)
  url='file://'+str(cache)+'?compression='+codec+'&store='+urllib.parse.quote(str(d/'store'),safe='/')
  subprocess.run([str(tool/'nix'),'copy','--offline','--to',url,dep],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True)
  outputs.append(entries(cache))
 rows.append(dict(codec=codec,exact_transport=outputs[0]==outputs[1],objects=outputs[0],second=outputs[1]if outputs[0]!=outputs[1]else None))
print(json.dumps(dict(source=source,dependent=dep,rows=rows),indent=2))
