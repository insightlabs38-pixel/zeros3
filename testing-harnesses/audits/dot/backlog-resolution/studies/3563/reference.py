import pathlib,sys,os,subprocess,hashlib,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\nbuild-users-group =\n')
tool=root/'usr/bin';call=lambda *a:subprocess.check_output([str(tool/a[0]),*map(str,a[1:])],env=env).decode().strip()
alphabet='0123456789abcdfghijklmnpqrsvwxyz'
def nix32(b):
 n=int.from_bytes(b,'little');return ''.join(alphabet[(n>>(5*i))&31]for i in reversed(range((len(b)*8+4)//5)))
def decode(h):
 n=0
 for c in h:n=(n<<5)|alphabet.index(c)
 b=n.to_bytes(32,'little');assert nix32(b)==h;return b
def store_hash(typ,digest,store,name):
 message=typ+':sha256:'+digest.hex()+':'+store+':'+name
 h=hashlib.sha256(message.encode()).digest();short=bytearray(20)
 for i,v in enumerate(h):short[i%20]^=v
 return nix32(short),hashlib.sha256(message.encode()).hexdigest()
def identity(p,ca,refs):
 store=str(pathlib.Path(p).parent);basename=pathlib.Path(p).name;claimed,name=basename.split('-',1)
 if ca.startswith('fixed:r:sha256:'):kind='source';digest=decode(ca[len('fixed:r:sha256:'):])
 elif ca.startswith('text:sha256:'):kind='text';digest=decode(ca[len('text:sha256:'):]);assert basename not in refs
 elif ca.startswith('fixed:sha256:'):kind='output:out';assert not refs;raw=decode(ca[len('fixed:sha256:'):]);digest=hashlib.sha256(('fixed:out:sha256:'+raw.hex()+':').encode()).digest()
 else:raise AssertionError(ca)
 if kind in ('source','text'):
  kind+=''.join(':'+str(pathlib.Path(store)/x)for x in sorted(refs)if x!=basename)
  if basename in refs:kind+=':self'
 h,receipt=store_hash(kind,digest,store,name);assert h==claimed,(p,h,claimed)
 return dict(store_path=p,ca=ca,references=refs,recomputed_hash=h,identity_message_sha=receipt)
rows=[]
r=json.load(open(pathlib.Path(__file__).parent.parent/'3555/out/result.json'))
for o in r['objects']:
 f=o['fields'];p=f['StorePath'];ca=f['CA'];refs=f['References'].split();a=identity(p,ca,refs)
 if ca.startswith('text:'):assert hashlib.sha256(pathlib.Path(p).read_bytes()).digest()==decode(ca[len('text:sha256:'):])
 else:assert o['nar_sha']==decode(ca[len('fixed:r:sha256:'):]).hex()
 rows.append(a)
flat=call('nix','store','add','--offline','--mode','flat',d/'control/file');meta=json.loads(call('nix','path-info','--offline','--json',flat))
if isinstance(meta,list):meta=meta[0]
else:meta=meta[flat]
ca=meta['ca'];refs=[pathlib.Path(x).name for x in meta['references']];assert hashlib.sha256(pathlib.Path(flat).read_bytes()).digest()==decode(ca[len('fixed:sha256:'):])
rows.append(identity(flat,ca,refs))
print(json.dumps(rows,indent=2))
